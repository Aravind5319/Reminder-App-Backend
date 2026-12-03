package services

import (
	"fmt"
	"strings"
	"time"

	"openruntimes/handler/internal/config"
	"openruntimes/handler/internal/models"

	"github.com/appwrite/sdk-for-go/databases"
)

type RecordsService struct {
	Config    *config.Config
	Databases *databases.Databases
}

func NewRecordsService(cfg *config.Config, db *databases.Databases) *RecordsService {
	return &RecordsService{
		Config:    cfg,
		Databases: db,
	}
}

func mapAppwriteRecord(id string, r models.AppwriteRecord) models.RecordItem {
	return models.RecordItem{
		ID:          id,
		Title:       r.Title,
		Subtitle:    r.Description,
		Description: r.Description,
		Category:    r.CategoryID,
		CategoryID:  r.CategoryID,
		Type:        r.Type,
		Thumbnail:   r.Thumbnail,
		Date:        r.Date,
		Status:      r.Status,
	}
}

func (s *RecordsService) ListRecords() ([]models.RecordItem, error) {
	response, err := s.Databases.ListDocuments(
		s.Config.DatabaseID,
		s.Config.ColRecords,
	)
	if err != nil {
		return nil, err
	}

	var customList struct {
		Documents []models.AppwriteRecord `json:"documents"`
	}
	if err := response.Decode(&customList); err != nil {
		return nil, fmt.Errorf("failed to decode records list: %w", err)
	}

	results := make([]models.RecordItem, len(customList.Documents))
	for i, doc := range customList.Documents {
		docID := doc.ID
		if i < len(response.Documents) && response.Documents[i].Id != "" {
			docID = response.Documents[i].Id
		}
		results[i] = mapAppwriteRecord(docID, doc)
	}

	return results, nil
}

func (s *RecordsService) GetRecord(id string) (*models.RecordItem, error) {
	doc, err := s.Databases.GetDocument(
		s.Config.DatabaseID,
		s.Config.ColRecords,
		id,
	)
	if err != nil {
		return nil, err
	}

	var raw models.AppwriteRecord
	if err := doc.Decode(&raw); err != nil {
		return nil, fmt.Errorf("failed to decode record: %w", err)
	}

	item := mapAppwriteRecord(doc.Id, raw)
	return &item, nil
}

func (s *RecordsService) CreateRecord(req models.RecordItem) (*models.RecordItem, error) {
	description := strings.TrimSpace(req.Description)
	if description == "" {
		description = strings.TrimSpace(req.Subtitle)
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

	data := map[string]interface{}{
		"title": strings.TrimSpace(req.Title),
		"date":  dateStr,
	}

	if description != "" {
		data["description"] = description
	}
	if categoryID != "" {
		data["categoryId"] = categoryID
	}
	if strings.TrimSpace(req.Type) != "" {
		data["type"] = strings.TrimSpace(req.Type)
	}
	if strings.TrimSpace(req.Status) != "" {
		data["status"] = strings.TrimSpace(req.Status)
	}
	if isValidHttpURL(req.Thumbnail) {
		data["thumbnail"] = strings.TrimSpace(req.Thumbnail)
	}

	doc, err := s.Databases.CreateDocument(
		s.Config.DatabaseID,
		s.Config.ColRecords,
		"unique()",
		data,
	)
	if err != nil {
		return nil, err
	}

	var created models.AppwriteRecord
	if err := doc.Decode(&created); err != nil {
		return nil, fmt.Errorf("failed to decode newly created record: %w", err)
	}

	mapped := mapAppwriteRecord(doc.Id, created)
	return &mapped, nil
}

func (s *RecordsService) UpdateRecord(id string, req map[string]interface{}) (*models.RecordItem, error) {
	updateData := map[string]interface{}{}

	if title, ok := req["title"].(string); ok {
		updateData["title"] = strings.TrimSpace(title)
	}
	if desc, ok := req["description"].(string); ok {
		updateData["description"] = strings.TrimSpace(desc)
	} else if sub, ok := req["subtitle"].(string); ok {
		updateData["description"] = strings.TrimSpace(sub)
	}

	if catID, ok := req["categoryId"].(string); ok && strings.TrimSpace(catID) != "" {
		updateData["categoryId"] = strings.TrimSpace(catID)
	} else if cat, ok := req["category"].(string); ok && strings.TrimSpace(cat) != "" {
		updateData["categoryId"] = strings.TrimSpace(cat)
	}

	if dateVal, ok := req["date"].(string); ok && strings.TrimSpace(dateVal) != "" {
		updateData["date"] = formatToAppwriteDate(dateVal)
	}

	if thumb, ok := req["thumbnail"].(string); ok {
		trimmed := strings.TrimSpace(thumb)
		if trimmed == "" {
			updateData["thumbnail"] = nil
		} else if isValidHttpURL(trimmed) {
			updateData["thumbnail"] = trimmed
		}
	}

	if statusVal, ok := req["status"].(string); ok {
		updateData["status"] = strings.TrimSpace(statusVal)
	}
	if typeVal, ok := req["type"].(string); ok {
		updateData["type"] = strings.TrimSpace(typeVal)
	}

	doc, err := s.Databases.UpdateDocument(
		s.Config.DatabaseID,
		s.Config.ColRecords,
		id,
		s.Databases.WithUpdateDocumentData(updateData),
	)
	if err != nil {
		return nil, err
	}

	var updated models.AppwriteRecord
	if err := doc.Decode(&updated); err != nil {
		return nil, fmt.Errorf("failed to decode updated record: %w", err)
	}

	mapped := mapAppwriteRecord(doc.Id, updated)
	return &mapped, nil
}

func (s *RecordsService) DeleteRecord(id string) error {
	_, err := s.Databases.DeleteDocument(
		s.Config.DatabaseID,
		s.Config.ColRecords,
		id,
	)
	return err
}
