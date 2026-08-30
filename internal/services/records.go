package services

import (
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

	var records []models.RecordItem
	for _, doc := range response.Documents {
		var record models.RecordItem
		if err := doc.Decode(&record); err == nil {
			record.ID = doc.Id
			records = append(records, record)
		}
	}

	return records, nil
}
