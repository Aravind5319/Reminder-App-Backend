package services

import (
	"openruntimes/handler/internal/config"
	"openruntimes/handler/internal/models"
	
	"github.com/appwrite/sdk-for-go/databases"
)

type DashboardService struct {
	Config           *config.Config
	Databases        *databases.Databases
	RemindersService *RemindersService
	ProjectsService  *ProjectsService
}

func NewDashboardService(cfg *config.Config, db *databases.Databases) *DashboardService {
	return &DashboardService{
		Config:           cfg,
		Databases:        db,
		RemindersService: NewRemindersService(cfg, db),
		ProjectsService:  NewProjectsService(cfg, db),
	}
}

func (s *DashboardService) GetDashboardData() (*models.DashboardData, error) {
	reminders, err := s.RemindersService.ListReminders()
	if err != nil {
		return nil, err
	}
	projects, err := s.ProjectsService.ListProjects()
	if err != nil {
		return nil, err
	}

	data := &models.DashboardData{
		ActiveProjects: projects,
		UpcomingTasks:  reminders,
		RecentActivity: []models.ActivityLog{},
		PriorityTasks:  []models.Reminder{},
		Stats:          models.DashboardStats{},
	}

	for _, r := range reminders {
		// Populate stats based on status
		switch r.Status {
		case "TODO":
			data.Stats.Todo++
		case "IN_PROGRESS":
			data.Stats.InProgress++
		case "WAITING":
			data.Stats.Waiting++
		}

		if r.Priority {
			data.PriorityTasks = append(data.PriorityTasks, r)
		}
	}

	// Mock Recent Activity for now
	data.RecentActivity = []models.ActivityLog{
		{ID: "1", Action: "Completed", Label: "Website Redesign", Status: "active"},
		{ID: "2", Action: "Created", Label: "Update dependencies", Status: "normal"},
	}

	return data, nil
}
