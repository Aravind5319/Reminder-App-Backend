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

	var categories []models.Category
	for _, doc := range response.Documents {
		var category models.Category
		if err := doc.Decode(&category); err == nil {
			category.ID = doc.Id
			categories = append(categories, category)
		} else {
			fmt.Printf("Warning: Failed to decode category %s: %v\n", doc.Id, err)
		}
	}

	return categories, nil
}
