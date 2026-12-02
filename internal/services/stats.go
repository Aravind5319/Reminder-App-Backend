package services

import (
	"openruntimes/handler/internal/config"
	"openruntimes/handler/internal/models"
	
	"github.com/appwrite/sdk-for-go/databases"
)

type StatsService struct {
	Config           *config.Config
	Databases        *databases.Databases
	RemindersService *RemindersService
	ProjectsService  *ProjectsService
}

func NewStatsService(cfg *config.Config, db *databases.Databases) *StatsService {
	return &StatsService{
		Config:           cfg,
		Databases:        db,
		RemindersService: NewRemindersService(cfg, db),
		ProjectsService:  NewProjectsService(cfg, db),
	}
}

func (s *StatsService) GetStats() (*models.StatsData, error) {
	reminders, err := s.RemindersService.ListReminders()
	if err != nil {
		return nil, err
	}
	projects, err := s.ProjectsService.ListProjects()
	if err != nil {
		return nil, err
	}

	tasksCompleted := 0
	for _, r := range reminders {
		if r.IsEnabled == "completed" || r.IsEnabled == "false" || r.Status == "DONE" || r.Status == "completed" {
			tasksCompleted++
		}
	}

	stats := &models.StatsData{
		TasksCompleted: tasksCompleted,
		SuccessRate:    92, // Placeholder calculation
		HoursLogged:    45, // Placeholder
		ActiveProjects: len(projects),
		WeeklyWork:     []int{3, 5, 2, 8, 4, 7, 5},
		OnTimeVsMissed: models.OnTimeVsMissed{
			OnTime: 85,
			Missed: 15,
		},
	}

	return stats, nil
}
