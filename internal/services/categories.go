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
	Scope     UserScope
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

	out := make([]models.Category, 0, len(customList.Documents))
	for i := range customList.Documents {
		if i < len(response.Documents) && !DocBelongsToUser(response.Documents[i].Permissions, s.Scope) {
			continue
		}
		cat := customList.Documents[i]
		if i < len(response.Documents) {
			cat.ID = response.Documents[i].Id
		}
		if cat.Icons == "" && cat.Icon != "" {
			cat.Icons = cat.Icon
		}
		if cat.Icon == "" && cat.Icons != "" {
			cat.Icon = cat.Icons
		}
		out = append(out, cat)
	}

	return out, nil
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
		CreateDocOptions(s.Databases, s.Scope.UserID)...,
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

func (s *CategoriesService) UpdateCategory(categoryID string, input models.Category) (*models.Category, error) {
	updateData := map[string]interface{}{}
	if strings.TrimSpace(input.Name) != "" {
		updateData["name"] = strings.TrimSpace(input.Name)
	}
	if strings.TrimSpace(input.Color) != "" {
		updateData["color"] = strings.TrimSpace(input.Color)
	}
	if input.Description != "" {
		updateData["description"] = strings.TrimSpace(input.Description)
	}
	icon := strings.TrimSpace(input.Icon)
	if icon == "" {
		icon = strings.TrimSpace(input.Icons)
	}
	if icon != "" {
		if icon == "__CLEAR__" {
			updateData["icon"] = ""
		} else {
			updateData["icon"] = icon
		}
	}

	updated, err := s.Databases.UpdateDocument(
		s.Config.DatabaseID,
		s.Config.ColCategories,
		categoryID,
		s.Databases.WithUpdateDocumentData(updateData),
	)
	if err != nil {
		return nil, err
	}

	var decoded models.Category
	_ = updated.Decode(&decoded)
	decoded.ID = updated.Id
	if decoded.Icon == "" {
		decoded.Icon = decoded.Icons
	}
	if decoded.Icons == "" {
		decoded.Icons = decoded.Icon
	}
	return &decoded, nil
}

func (s *CategoriesService) DeleteCategory(categoryID string) error {
	_, err := s.Databases.DeleteDocument(
		s.Config.DatabaseID,
		s.Config.ColCategories,
		categoryID,
	)
	return err
}
