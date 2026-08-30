package services

import (
	"fmt"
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

func (s *RecordsService) ListRecords() ([]models.RecordItem, error) {
	response, err := s.Databases.ListDocuments(
		s.Config.DatabaseID,
		s.Config.ColRecords,
	)
	if err != nil {
		return nil, err
	}

	var customList struct {
		Documents []models.RecordItem `json:"documents"`
	}
	if err := response.Decode(&customList); err != nil {
		return nil, fmt.Errorf("failed to decode list: %w", err)
	}

	for i := range customList.Documents {
		customList.Documents[i].ID = response.Documents[i].Id
	}

	return customList.Documents, nil
}

func (s *RecordsService) CreateRecord(req models.RecordItem) (*models.RecordItem, error) {
	data := map[string]interface{}{
		"title":    req.Title,
		"subtitle": req.Subtitle,
		"category": req.Category,
		"type":     req.Type,
		"date":     req.Date,
	}

	if req.ProjectId != "" {
		data["projectId"] = req.ProjectId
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

	var newRecord models.RecordItem
	if err := doc.Decode(&newRecord); err == nil {
		newRecord.ID = doc.Id
		return &newRecord, nil
	}
	return nil, fmt.Errorf("failed to decode newly created record: %v", err)
}
