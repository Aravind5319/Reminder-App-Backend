package services

import (
	"fmt"
	"strings"

	"openruntimes/handler/internal/config"
	"openruntimes/handler/internal/models"

	"github.com/appwrite/sdk-for-go/databases"
	"github.com/appwrite/sdk-for-go/id"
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
		if customList.Documents[i].Icons == "" && customList.Documents[i].Icon != "" {
			customList.Documents[i].Icons = customList.Documents[i].Icon
		}
		if customList.Documents[i].Icon == "" && customList.Documents[i].Icons != "" {
			customList.Documents[i].Icon = customList.Documents[i].Icons
		}
	}

	return customList.Documents, nil
}

func (s *CategoriesService) CreateCategory(input models.Category) (*models.Category, error) {
	name := strings.TrimSpace(input.Name)
	if name == "" {
		return nil, fmt.Errorf("category name is required")
	}
	color := strings.TrimSpace(input.Color)
	if color == "" {
		color = "#00E5FF"
	}
	icon := strings.TrimSpace(input.Icon)
	if icon == "" {
		icon = strings.TrimSpace(input.Icons)
	}
	desc := strings.TrimSpace(input.Description)

	docData := map[string]interface{}{
		"name":        name,
		"color":       color,
		"description": desc,
	}
	if icon != "" {
		docData["icon"] = icon
	}

	created, err := s.Databases.CreateDocument(
		s.Config.DatabaseID,
		s.Config.ColCategories,
		id.Unique(),
		docData,
	)
	if err != nil {
		return nil, err
	}

	return &models.Category{
		ID:          created.Id,
		Name:        name,
		Color:       color,
		Icon:        icon,
		Icons:       icon,
		Description: desc,
	}, nil
}

func (s *CategoriesService) DeleteCategory(categoryID string) error {
	_, err := s.Databases.DeleteDocument(
		s.Config.DatabaseID,
		s.Config.ColCategories,
		categoryID,
	)
	return err
}
