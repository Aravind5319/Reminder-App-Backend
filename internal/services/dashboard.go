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
		ActiveProjects:   projects,
		UpcomingTasks:    reminders,
		ActivityLogs:     []models.ActivityLog{},
		TaskStatusCounts: make(map[string]int),
	}

	// Calculate TaskStatusCounts from reminders
	for _, r := range reminders {
		data.TaskStatusCounts[r.Status]++
		if r.Priority {
			// Find the first priority task
			if data.PriorityTask == nil {
				// Make a copy
				taskCopy := r
				data.PriorityTask = &taskCopy
			}
		}
	}

	// Mock Activity Logs for now since we don't have a service for it yet
	data.ActivityLogs = []models.ActivityLog{
		{ID: "1", Action: "Project completed", Target: "Website Redesign", Timestamp: "2 hours ago"},
		{ID: "2", Action: "Task added", Target: "Update dependencies", Timestamp: "5 hours ago"},
	}

	return data, nil
}
