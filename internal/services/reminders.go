package services

import (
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
		s.Config.ColReminders,
	)
	if err != nil {
		return nil, err
	}

	var reminders []models.Reminder
	
	for _, doc := range response.Documents {
		var reminder models.Reminder
		if err := doc.Decode(&reminder); err == nil {
			reminder.ID = doc.Id
			reminders = append(reminders, reminder)
		}
	}

	return reminders, nil
}
