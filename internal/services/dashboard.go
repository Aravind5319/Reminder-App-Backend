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
		isDisabled := r.IsEnabled == "completed" || r.IsEnabled == "false" || r.IsEnabled == "0"
		switch r.Status {
		case "IN_PROGRESS":
			data.Stats.InProgress++
		case "WAITING":
			data.Stats.Waiting++
		case "DONE", "completed":
			// Completed reminders are not counted in pending buckets
		default:
			if !isDisabled {
				data.Stats.Todo++
			}
		}

		if !isDisabled && len(data.PriorityTasks) < 5 {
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
