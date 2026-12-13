package services

import (
	"fmt"
	"openruntimes/handler/internal/config"
	"openruntimes/handler/internal/models"

	"github.com/appwrite/sdk-for-go/databases"
)

type TasksService struct {
	Config    *config.Config
	Databases *databases.Databases
	Scope     UserScope
}

func NewTasksService(cfg *config.Config, db *databases.Databases) *TasksService {
	return &TasksService{
		Config:    cfg,
		Databases: db,
	}
}

func (s *TasksService) ListTasks() ([]models.Task, error) {
	if s.Config.ColTasks == "" {
		return []models.Task{}, nil
	}

	response, err := s.Databases.ListDocuments(
		s.Config.DatabaseID,
		s.Config.ColTasks,
	)
	if err != nil {
		return nil, err
	}

	var rawList struct {
		Documents []struct {
			Title      string `json:"title"`
			Name       string `json:"name"`
			Category   string `json:"category"`
			CategoryID string `json:"categoryId"`
			ProjectID  string `json:"projectId"`
			Status     string `json:"status"`
			DueDate    string `json:"dueDate"`
		} `json:"documents"`
	}
	if err := response.Decode(&rawList); err != nil {
		return nil, fmt.Errorf("failed to decode tasks list: %w", err)
	}

	tasks := make([]models.Task, 0, len(rawList.Documents))
	for i, doc := range rawList.Documents {
		if i < len(response.Documents) && !DocBelongsToUser(response.Documents[i].Permissions, s.Scope) {
			continue
		}
		title := doc.Title
		if title == "" {
			title = doc.Name
		}
		category := doc.Category
		if category == "" {
			category = doc.CategoryID
		}
		tasks = append(tasks, models.Task{
			ID:        response.Documents[i].Id,
			Title:     title,
			Category:  category,
			ProjectId: doc.ProjectID,
			Status:    doc.Status,
			DueDate:   doc.DueDate,
		})
	}

	return tasks, nil
}
