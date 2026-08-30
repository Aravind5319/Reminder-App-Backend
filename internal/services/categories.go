package services

import (
	"fmt"
	"openruntimes/handler/internal/config"
	"openruntimes/handler/internal/models"
	
	"github.com/appwrite/sdk-for-go/databases"
)

type CategoriesService struct {
	Config    *config.Config
	Databases *databases.Databases
}

func NewCategoriesService(cfg *config.Config, db *databases.Databases) *CategoriesService {
	return &CategoriesService{
		Config:    cfg,
		Databases: db,
	}
}

func (s *CategoriesService) ListCategories() ([]models.Category, error) {
	response, err := s.Databases.ListDocuments(
		s.Config.DatabaseID,
		s.Config.ColCategories,
	)
	if err != nil {
		return nil, err
	}

	var customList struct {
		Documents []models.Category `json:"documents"`
	}
	if err := response.Decode(&customList); err != nil {
		return nil, fmt.Errorf("failed to decode list: %w", err)
	}

	for i := range customList.Documents {
		customList.Documents[i].ID = response.Documents[i].Id
	}

	return customList.Documents, nil
}
