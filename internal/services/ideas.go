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

type IdeasService struct {
	Config    *config.Config
	Databases *databases.Databases
	Scope     UserScope
}

func NewIdeasService(cfg *config.Config, db *databases.Databases) *IdeasService {
	return &IdeasService{
		Config:    cfg,
		Databases: db,
	}
}

func (s *IdeasService) collectionID() (string, error) {
	colID, err := resolveCollectionID(s.Config, s.Config.ColIdeas, "ideas")
	if err != nil {
		return "", err
	}
	s.Config.ColIdeas = colID
	return colID, nil
}

func parseStoredIdeaPayload(raw string) models.IdeaPayload {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return models.IdeaPayload{Docs: []string{}}
	}
	if strings.HasPrefix(trimmed, "{") {
		var parsed models.IdeaPayload
		if err := json.Unmarshal([]byte(trimmed), &parsed); err == nil {
			if parsed.Docs == nil {
				parsed.Docs = []string{}
			}
			return parsed
		}
	}
	return models.IdeaPayload{
		Title:   "Untitled Idea",
		Content: trimmed,
		Stage:   "Spark",
		Docs:    []string{},
	}
}

func encodeStoredIdeaPayload(p models.IdeaPayload) string {
	stage := strings.TrimSpace(p.Stage)
	if stage == "" {
		stage = "Spark"
	}
	encoded, err := json.Marshal(models.IdeaPayload{
		Title:   strings.TrimSpace(p.Title),
		Content: strings.TrimSpace(p.Content),
		Stage:   stage,
		Pinned:  p.Pinned,
		Docs:    filterValidHttpURLs(p.Docs),
	})
	if err != nil {
		return `{"docs":[]}`
	}
	return string(encoded)
}

func mergeIdeaDocs(scalarDoc string, payloadDocs []string) []string {
	candidates := make([]string, 0, len(payloadDocs)+1)
	if strings.TrimSpace(scalarDoc) != "" {
		candidates = append(candidates, scalarDoc)
	}
	candidates = append(candidates, payloadDocs...)
	return filterValidHttpURLs(candidates)
}

func mapAppwriteIdea(id string, i models.AppwriteIdea) models.IdeaItem {
	payload := parseStoredIdeaPayload(i.Idea)
	docs := mergeIdeaDocs(i.Docs, payload.Docs)
	stage := strings.TrimSpace(payload.Stage)
	if stage == "" {
		stage = "Spark"
	}
	return models.IdeaItem{
		ID:         id,
		Title:      payload.Title,
		Content:    payload.Content,
		Stage:      stage,
		Pinned:     payload.Pinned,
		Category:   i.CategoryID,
		CategoryID: i.CategoryID,
		Thumbnail:  i.Thumbnail,
		Date:       i.Date,
		Docs:       docs,
		RawIdea:    i.Idea,
	}
}

func (s *IdeasService) ListIdeas() ([]models.IdeaItem, error) {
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
		Documents []models.AppwriteIdea `json:"documents"`
	}
	if err := resp.Decode(&customList); err != nil {
		return nil, fmt.Errorf("failed to decode ideas list: %w", err)
	}

	ideas := make([]models.IdeaItem, 0, len(customList.Documents))
	for i := len(customList.Documents) - 1; i >= 0; i-- {
		if i < len(resp.Documents) && !DocBelongsToUser(resp.Documents[i].Permissions, s.Scope) {
			continue
		}
		raw := customList.Documents[i]
		docID := raw.ID
		if i < len(resp.Documents) && resp.Documents[i].Id != "" {
			docID = resp.Documents[i].Id
		}
		ideas = append(ideas, mapAppwriteIdea(docID, raw))
	}
	return ideas, nil
}

func (s *IdeasService) GetIdea(id string) (*models.IdeaItem, error) {
	colID, err := s.collectionID()
	if err != nil {
		return nil, err
	}
	doc, err := s.Databases.GetDocument(s.Config.DatabaseID, colID, id)
	if err != nil {
		return nil, err
	}
	var raw models.AppwriteIdea
	if err := doc.Decode(&raw); err != nil {
		return nil, fmt.Errorf("failed to decode idea: %w", err)
	}
	mapped := mapAppwriteIdea(doc.Id, raw)
	return &mapped, nil
}

func (s *IdeasService) CreateIdea(req models.IdeaItem) (*models.IdeaItem, error) {
	colID, err := s.collectionID()
	if err != nil {
		return nil, err
	}

	categoryID := strings.TrimSpace(req.CategoryID)
	if categoryID == "" {
		categoryID = strings.TrimSpace(req.Category)
	}

	dateStr := strings.TrimSpace(req.Date)
	if dateStr == "" {
		dateStr = time.Now().UTC().Format(time.RFC3339)
	} else {
		dateStr = formatToAppwriteDate(dateStr)
	}

	docs := filterValidHttpURLs(req.Docs)
	encodedIdea := encodeStoredIdeaPayload(models.IdeaPayload{
		Title:   req.Title,
		Content: req.Content,
		Stage:   req.Stage,
		Pinned:  req.Pinned,
		Docs:    docs,
	})

	data := map[string]interface{}{
		"date": dateStr,
		"idea": encodedIdea,
	}
	if categoryID != "" {
		data["category_id"] = categoryID
	}
	if isValidHttpURL(req.Thumbnail) {
		data["thumbnail"] = strings.TrimSpace(req.Thumbnail)
	}
	// Note: Appwrite `ideas.docs` column is a single URL field (non-array).
	// Store the first URL in `docs` while retaining the full list in `idea` JSON.
	if len(docs) > 0 {
		data["docs"] = docs[0]
	}

	doc, err := s.Databases.CreateDocument(s.Config.DatabaseID, colID, "unique()", data, CreateDocOptions(s.Databases, s.Scope.UserID)...)
	if err != nil {
		return nil, err
	}
	var raw models.AppwriteIdea
	if err := doc.Decode(&raw); err != nil {
		return nil, fmt.Errorf("failed to decode newly created idea: %w", err)
	}
	mapped := mapAppwriteIdea(doc.Id, raw)
	return &mapped, nil
}

func (s *IdeasService) UpdateIdea(id string, req map[string]interface{}) (*models.IdeaItem, error) {
	colID, err := s.collectionID()
	if err != nil {
		return nil, err
	}
	existing, err := s.GetIdea(id)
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

	if thumb, ok := req["thumbnail"].(string); ok {
		if isValidHttpURL(thumb) {
			updateData["thumbnail"] = strings.TrimSpace(thumb)
		} else {
			updateData["thumbnail"] = nil
		}
	}

	if d, ok := req["date"].(string); ok && strings.TrimSpace(d) != "" {
		updateData["date"] = formatToAppwriteDate(d)
	}

	nextPayload := models.IdeaPayload{
		Title:   existing.Title,
		Content: existing.Content,
		Stage:   existing.Stage,
		Pinned:  existing.Pinned,
		Docs:    existing.Docs,
	}
	ideaChanged := false

	if title, ok := req["title"].(string); ok {
		nextPayload.Title = strings.TrimSpace(title)
		ideaChanged = true
	}
	if content, ok := req["content"].(string); ok {
		nextPayload.Content = strings.TrimSpace(content)
		ideaChanged = true
	}
	if stage, ok := req["stage"].(string); ok && strings.TrimSpace(stage) != "" {
		nextPayload.Stage = strings.TrimSpace(stage)
		ideaChanged = true
	}
	if pinned, ok := req["pinned"].(bool); ok {
		nextPayload.Pinned = pinned
		ideaChanged = true
	}
	if rawDocs, ok := req["docs"].([]interface{}); ok {
		nextDocs := make([]string, 0, len(rawDocs))
		for _, item := range rawDocs {
			if u, okStr := item.(string); okStr {
				nextDocs = append(nextDocs, u)
			}
		}
		cleanDocs := filterValidHttpURLs(nextDocs)
		nextPayload.Docs = cleanDocs
		ideaChanged = true
		if len(cleanDocs) > 0 {
			updateData["docs"] = cleanDocs[0]
		} else {
			updateData["docs"] = nil
		}
	}

	if ideaChanged {
		updateData["idea"] = encodeStoredIdeaPayload(nextPayload)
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
	var raw models.AppwriteIdea
	if err := doc.Decode(&raw); err != nil {
		return nil, fmt.Errorf("failed to decode updated idea: %w", err)
	}
	mapped := mapAppwriteIdea(doc.Id, raw)
	return &mapped, nil
}

func (s *IdeasService) RemoveDoc(ideaID, targetURL string) (*models.IdeaItem, error) {
	existing, err := s.GetIdea(ideaID)
	if err != nil {
		return nil, err
	}
	filtered := make([]interface{}, 0, len(existing.Docs))
	for _, u := range existing.Docs {
		if u != targetURL {
			filtered = append(filtered, u)
		}
	}
	return s.UpdateIdea(ideaID, map[string]interface{}{
		"docs": filtered,
	})
}

func (s *IdeasService) DeleteIdea(id string) error {
	colID, err := s.collectionID()
	if err != nil {
		return err
	}
	_, err = s.Databases.DeleteDocument(s.Config.DatabaseID, colID, id)
	return err
}
