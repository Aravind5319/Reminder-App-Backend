package services

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"openruntimes/handler/internal/config"
	"openruntimes/handler/internal/models"

	"github.com/appwrite/sdk-for-go/databases"
)

type NotesService struct {
	Config    *config.Config
	Databases *databases.Databases
	Scope     UserScope
}

func NewNotesService(cfg *config.Config, db *databases.Databases) *NotesService {
	return &NotesService{
		Config:    cfg,
		Databases: db,
	}
}

func (s *NotesService) collectionID() (string, error) {
	colID, err := resolveCollectionID(s.Config, s.Config.ColNotes, "notes")
	if err != nil {
		return "", err
	}
	s.Config.ColNotes = colID
	return colID, nil
}

func parseStoredNotePayload(raw string) models.NotePayload {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return models.NotePayload{}
	}
	if strings.HasPrefix(trimmed, "{") {
		var parsed models.NotePayload
		if err := json.Unmarshal([]byte(trimmed), &parsed); err == nil {
			return parsed
		}
	}
	return models.NotePayload{
		Title:   "Quick Note",
		Content: trimmed,
	}
}

func encodeStoredNotePayload(p models.NotePayload) string {
	docs := p.Docs
	if docs == nil {
		docs = []string{}
	}
	encoded, err := json.Marshal(models.NotePayload{
		Title:      strings.TrimSpace(p.Title),
		Content:    strings.TrimSpace(p.Content),
		IsPersonal: p.IsPersonal,
		Pinned:     p.Pinned,
		Docs:       docs,
	})
	if err != nil {
		return "{}"
	}
	return string(encoded)
}

func mapAppwriteNote(id string, n models.AppwriteNote) models.NoteItem {
	payload := parseStoredNotePayload(n.Notes)
	isPersonal := payload.IsPersonal || strings.EqualFold(strings.TrimSpace(n.CategoryID), "Personal")
	docs := payload.Docs
	if docs == nil {
		docs = []string{}
	}
	return models.NoteItem{
		ID:         id,
		Title:      payload.Title,
		Content:    payload.Content,
		Category:   n.CategoryID,
		CategoryID: n.CategoryID,
		IsPersonal: isPersonal,
		Pinned:     payload.Pinned,
		Date:       n.Date,
		Docs:       docs,
		RawNotes:   n.Notes,
	}
}

func (s *NotesService) ListNotes() ([]models.NoteItem, error) {
	colID, err := s.collectionID()
	if err != nil {
		return nil, err
	}

	resp, err := s.Databases.ListDocuments(
		s.Config.DatabaseID,
		colID,
	)
	if err != nil {
		return nil, err
	}

	var customList struct {
		Documents []models.AppwriteNote `json:"documents"`
	}
	if err := resp.Decode(&customList); err != nil {
		return nil, fmt.Errorf("failed to decode notes list: %w", err)
	}

	notes := make([]models.NoteItem, 0, len(customList.Documents))
	for i := len(customList.Documents) - 1; i >= 0; i-- {
		if i < len(resp.Documents) && !DocBelongsToUser(resp.Documents[i].Permissions, s.Scope) {
			continue
		}
		raw := customList.Documents[i]
		docID := raw.ID
		if i < len(resp.Documents) && resp.Documents[i].Id != "" {
			docID = resp.Documents[i].Id
		}
		notes = append(notes, mapAppwriteNote(docID, raw))
	}
	return notes, nil
}

func (s *NotesService) GetNote(id string) (*models.NoteItem, error) {
	colID, err := s.collectionID()
	if err != nil {
		return nil, err
	}
	doc, err := s.Databases.GetDocument(s.Config.DatabaseID, colID, id)
	if err != nil {
		return nil, err
	}
	var raw models.AppwriteNote
	if err := doc.Decode(&raw); err != nil {
		return nil, fmt.Errorf("failed to decode note: %w", err)
	}
	mapped := mapAppwriteNote(doc.Id, raw)
	return &mapped, nil
}

func (s *NotesService) CreateNote(req models.NoteItem) (*models.NoteItem, error) {
	colID, err := s.collectionID()
	if err != nil {
		return nil, err
	}

	categoryID := strings.TrimSpace(req.CategoryID)
	if categoryID == "" {
		categoryID = strings.TrimSpace(req.Category)
	}
	if categoryID == "" && req.IsPersonal {
		categoryID = "Personal"
	}

	dateStr := strings.TrimSpace(req.Date)
	if dateStr == "" {
		dateStr = time.Now().UTC().Format(time.RFC3339)
	} else {
		dateStr = formatToAppwriteDate(dateStr)
	}

	title := strings.TrimSpace(req.Title)
	content := strings.TrimSpace(req.Content)
	if title == "" && content != "" {
		firstLine := strings.Split(content, "\n")[0]
		if len(firstLine) > 48 {
			title = firstLine[:48] + "..."
		} else {
			title = firstLine
		}
	}

	encodedNotes := encodeStoredNotePayload(models.NotePayload{
		Title:      title,
		Content:    content,
		IsPersonal: req.IsPersonal,
		Pinned:     req.Pinned,
		Docs:       req.Docs,
	})

	data := map[string]interface{}{
		"date":  dateStr,
		"notes": encodedNotes,
	}
	if categoryID != "" {
		data["category_id"] = categoryID
	}

	doc, err := s.Databases.CreateDocument(s.Config.DatabaseID, colID, "unique()", data, CreateDocOptions(s.Databases, s.Scope.UserID)...)
	if err != nil {
		return nil, err
	}
	var raw models.AppwriteNote
	if err := doc.Decode(&raw); err != nil {
		return nil, fmt.Errorf("failed to decode newly created note: %w", err)
	}
	mapped := mapAppwriteNote(doc.Id, raw)
	return &mapped, nil
}

func (s *NotesService) UpdateNote(id string, req map[string]interface{}) (*models.NoteItem, error) {
	colID, err := s.collectionID()
	if err != nil {
		return nil, err
	}
	existing, err := s.GetNote(id)
	if err != nil {
		return nil, err
	}

	updateData := map[string]interface{}{}
	if catID, ok := req["categoryId"].(string); ok {
		updateData["category_id"] = strings.TrimSpace(catID)
	} else if cat, ok := req["category"].(string); ok {
		updateData["category_id"] = strings.TrimSpace(cat)
	} else if catSnake, ok := req["category_id"].(string); ok {
		updateData["category_id"] = strings.TrimSpace(catSnake)
	}

	if d, ok := req["date"].(string); ok && strings.TrimSpace(d) != "" {
		updateData["date"] = formatToAppwriteDate(d)
	}

	nextPayload := models.NotePayload{
		Title:      existing.Title,
		Content:    existing.Content,
		IsPersonal: existing.IsPersonal,
		Pinned:     existing.Pinned,
		Docs:       existing.Docs,
	}
	notesChanged := false
	if title, ok := req["title"].(string); ok {
		nextPayload.Title = strings.TrimSpace(title)
		notesChanged = true
	}
	if content, ok := req["content"].(string); ok {
		nextPayload.Content = strings.TrimSpace(content)
		notesChanged = true
	}
	if isPersonal, ok := req["isPersonal"].(bool); ok {
		nextPayload.IsPersonal = isPersonal
		notesChanged = true
	}
	if pinned, ok := req["pinned"].(bool); ok {
		nextPayload.Pinned = pinned
		notesChanged = true
	}
	if rawDocs, ok := req["docs"].([]interface{}); ok {
		nextDocs := make([]string, 0, len(rawDocs))
		for _, item := range rawDocs {
			if sVal, ok := item.(string); ok && strings.TrimSpace(sVal) != "" {
				nextDocs = append(nextDocs, strings.TrimSpace(sVal))
			}
		}
		nextPayload.Docs = nextDocs
		notesChanged = true
	} else if strDocs, ok := req["docs"].([]string); ok {
		nextPayload.Docs = strDocs
		notesChanged = true
	}

	if notesChanged {
		updateData["notes"] = encodeStoredNotePayload(nextPayload)
	}

	if len(updateData) == 0 {
		return existing, nil
	}

	doc, err := s.Databases.UpdateDocument(
		s.Config.DatabaseID,
		colID,
		id,
		s.Databases.WithUpdateDocumentData(updateData),
	)
	if err != nil {
		return nil, err
	}
	var raw models.AppwriteNote
	if err := doc.Decode(&raw); err != nil {
		return nil, fmt.Errorf("failed to decode updated note: %w", err)
	}
	mapped := mapAppwriteNote(doc.Id, raw)
	return &mapped, nil
}

func (s *NotesService) DeleteNote(id string) error {
	colID, err := s.collectionID()
	if err != nil {
		return err
	}
	_, err = s.Databases.DeleteDocument(s.Config.DatabaseID, colID, id)
	return err
}
