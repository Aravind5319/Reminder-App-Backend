package services

import (
	"sort"
	"strings"
	"time"

	"openruntimes/handler/internal/config"
	"openruntimes/handler/internal/models"

	"github.com/appwrite/sdk-for-go/databases"
)

type DashboardService struct {
	Config           *config.Config
	Databases        *databases.Databases
	RemindersService *RemindersService
	ProjectsService  *ProjectsService
	RecordsService   *RecordsService
}

func NewDashboardService(cfg *config.Config, db *databases.Databases) *DashboardService {
	return &DashboardService{
		Config:           cfg,
		Databases:        db,
		RemindersService: NewRemindersService(cfg, db),
		ProjectsService:  NewProjectsService(cfg, db),
		RecordsService:   NewRecordsService(cfg, db),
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
	records, err := s.RecordsService.ListRecords()
	if err != nil {
		records = []models.RecordItem{}
	}

	activeProjects := make([]models.Project, 0, len(projects))
	for _, p := range projects {
		if strings.EqualFold(p.Status, "Completed") || strings.EqualFold(p.Status, "Archived") {
			continue
		}
		activeProjects = append(activeProjects, p)
	}

	pendingReminders := make([]models.Reminder, 0, len(reminders))
	stats := models.DashboardStats{}

	for _, r := range reminders {
		isDisabled := strings.EqualFold(r.IsEnabled, "completed") ||
			strings.EqualFold(r.IsEnabled, "false") ||
			r.IsEnabled == "0" ||
			strings.EqualFold(r.Status, "DONE")

		switch strings.ToUpper(r.Status) {
		case "IN_PROGRESS":
			if !isDisabled {
				stats.InProgress++
			}
		case "WAITING":
			if !isDisabled {
				stats.Waiting++
			}
		case "DONE", "COMPLETED":
			// Completed reminders are excluded from active workload counters
		default:
			if !isDisabled {
				stats.Todo++
			}
		}

		if !isDisabled {
			pendingReminders = append(pendingReminders, r)
		}
	}

	// Sort pending reminders soonest-first so closest work appears at the top
	sort.SliceStable(pendingReminders, func(i, j int) bool {
		ti, oki := parseStatsDate(pendingReminders[i].ReminderTime)
		tj, okj := parseStatsDate(pendingReminders[j].ReminderTime)
		if oki != okj {
			return oki
		}
		if oki && !ti.Equal(tj) {
			return ti.Before(tj)
		}
		return pendingReminders[i].Title < pendingReminders[j].Title
	})

	priorityTasks := pendingReminders
	if len(priorityTasks) > 5 {
		priorityTasks = priorityTasks[:5]
	}

	upcomingTasks := pendingReminders
	if len(upcomingTasks) > 5 {
		upcomingTasks = upcomingTasks[:5]
	}

	type activityCandidate struct {
		log     models.ActivityLog
		sortAt  time.Time
		hasDate bool
	}
	var activityCandidates []activityCandidate

	for _, rec := range records {
		rawDate := rec.CompletedDate
		if strings.TrimSpace(rawDate) == "" {
			rawDate = rec.Date
		}
		parsed, ok := parseStatsDate(rawDate)
		activityCandidates = append(activityCandidates, activityCandidate{
			log: models.ActivityLog{
				ID:       "rec-" + rec.ID,
				Action:   "Completed",
				Label:    rec.Title,
				Status:   "active",
				Date:     rawDate,
				Kind:     "record",
				TargetID: rec.ID,
			},
			sortAt:  parsed,
			hasDate: ok,
		})
	}

	for _, proj := range activeProjects {
		for _, entry := range proj.ProgressEntries {
			parsed, ok := parseStatsDate(entry.Date)
			label := proj.Title
			if strings.TrimSpace(entry.Note) != "" {
				label = proj.Title + " · " + entry.Note
			}
			activityCandidates = append(activityCandidates, activityCandidate{
				log: models.ActivityLog{
					ID:       "proj-entry-" + entry.ID,
					Action:   "Logged",
					Label:    label,
					Status:   "created",
					Date:     entry.Date,
					Kind:     "project",
					TargetID: proj.ID,
				},
				sortAt:  parsed,
				hasDate: ok,
			})
		}
	}

	for _, rem := range reminders {
		isDone := strings.EqualFold(rem.IsEnabled, "completed") ||
			strings.EqualFold(rem.IsEnabled, "false") ||
			rem.IsEnabled == "0" ||
			strings.EqualFold(rem.Status, "DONE")
		parsed, ok := parseStatsDate(rem.ReminderTime)
		title := strings.TrimSpace(rem.Title)
		if title == "" {
			title = "Reminder"
		}
		action := "Created"
		status := "normal"
		if isDone {
			action = "Completed"
			status = "active"
		}
		activityCandidates = append(activityCandidates, activityCandidate{
			log: models.ActivityLog{
				ID:       "rem-" + rem.ID,
				Action:   action,
				Label:    title,
				Status:   status,
				Date:     rem.ReminderTime,
				Kind:     "reminder",
				TargetID: rem.ID,
			},
			sortAt:  parsed,
			hasDate: ok,
		})
	}

	sort.SliceStable(activityCandidates, func(i, j int) bool {
		if activityCandidates[i].hasDate != activityCandidates[j].hasDate {
			return activityCandidates[i].hasDate
		}
		if activityCandidates[i].hasDate && !activityCandidates[i].sortAt.Equal(activityCandidates[j].sortAt) {
			return activityCandidates[i].sortAt.After(activityCandidates[j].sortAt)
		}
		return activityCandidates[i].log.Label < activityCandidates[j].log.Label
	})

	recentActivity := make([]models.ActivityLog, 0, 5)
	for i := 0; i < len(activityCandidates) && i < 5; i++ {
		recentActivity = append(recentActivity, activityCandidates[i].log)
	}

	return &models.DashboardData{
		PriorityTasks:  priorityTasks,
		ActiveProjects: activeProjects,
		UpcomingTasks:  upcomingTasks,
		RecentActivity: recentActivity,
		Stats:          stats,
	}, nil
}
