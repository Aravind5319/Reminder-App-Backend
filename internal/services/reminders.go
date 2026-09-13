package services

import (
	"fmt"
	"openruntimes/handler/internal/config"
	"openruntimes/handler/internal/models"
	
	"github.com/appwrite/sdk-for-go/databases"
)

type RemindersService struct {
	Config    *config.Config
	Databases *databases.Databases
}

func NewRemindersService(cfg *config.Config, db *databases.Databases) *RemindersService {
	return &RemindersService{
		Config:    cfg,
		Databases: db,
	}
}

func (s *RemindersService) ListReminders() ([]models.Reminder, error) {
	// Query Appwrite
	response, err := s.Databases.ListDocuments(
		s.Config.DatabaseID,
		s.Config.ColTasks,
	)
	if err != nil {
		return nil, err
	}

	var customList struct {
		Documents []models.Reminder `json:"documents"`
	}
	if err := response.Decode(&customList); err != nil {
		return nil, fmt.Errorf("failed to decode list: %w", err)
	}

	for i := range customList.Documents {
		customList.Documents[i].ID = response.Documents[i].Id
	}

	return customList.Documents, nil
}

func (s *RemindersService) CreateReminder(req models.Reminder) (*models.Reminder, error) {
	// Appwrite expects a map for the document data
	data := map[string]interface{}{
		"title":    req.Title,
		"time":     req.Time,
		"date":     req.Date,
		"category": req.Category,
		"status":   req.Status,
		"priority": req.Priority,
	}

	doc, err := s.Databases.CreateDocument(
		s.Config.DatabaseID,
		s.Config.ColTasks,
		"unique()",
		data,
	)
	if err != nil {
		return nil, err
	}

	var newReminder models.Reminder
	if err := doc.Decode(&newReminder); err == nil {
		newReminder.ID = doc.Id
		return &newReminder, nil
	}
	return nil, fmt.Errorf("failed to decode newly created reminder: %v", err)
}

func (s *RemindersService) UpdateReminder(id string, req map[string]interface{}) (*models.Reminder, error) {
	doc, err := s.Databases.UpdateDocument(
		s.Config.DatabaseID,
		s.Config.ColTasks,
		id,
		req,
	)
	if err != nil {
		return nil, err
	}

	var updatedReminder models.Reminder
	if err := doc.Decode(&updatedReminder); err == nil {
		updatedReminder.ID = doc.Id
		return &updatedReminder, nil
	}
	return nil, fmt.Errorf("failed to decode updated reminder: %v", err)
}

func (s *RemindersService) DeleteReminder(id string) error {
	_, err := s.Databases.DeleteDocument(
		s.Config.DatabaseID,
		s.Config.ColTasks,
		id,
	)
	return err
}
