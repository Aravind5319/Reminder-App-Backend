package services

import (
	"math"
	"sort"
	"strings"
	"time"

	"openruntimes/handler/internal/config"
	"openruntimes/handler/internal/models"

	"github.com/appwrite/sdk-for-go/databases"
)

type StatsService struct {
	Config           *config.Config
	Databases        *databases.Databases
	RemindersService *RemindersService
	ProjectsService  *ProjectsService
	RecordsService   *RecordsService
}

func NewStatsService(cfg *config.Config, db *databases.Databases) *StatsService {
	return &StatsService{
		Config:           cfg,
		Databases:        db,
		RemindersService: NewRemindersService(cfg, db),
		ProjectsService:  NewProjectsService(cfg, db),
		RecordsService:   NewRecordsService(cfg, db),
	}
}

func parseStatsDate(raw string) (time.Time, bool) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return time.Time{}, false
	}

	layouts := []string{
		time.RFC3339,
		time.RFC3339Nano,
		"2006-01-02T15:04:05",
		"2006-01-02T15:04",
		"2006-01-02 15:04:05",
		"2006-01-02 15:04",
		"2006-01-02",
		"02-01-2006",
		"02/01/2006",
	}

	for _, layout := range layouts {
		if t, err := time.Parse(layout, trimmed); err == nil {
			return t.In(time.Local), true
		}
	}

	return time.Time{}, false
}

func startOfDay(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
}

func matchesWorkspaceFilter(filter, categoryName, categoryID string) bool {
	if filter == "" || strings.EqualFold(filter, "All") || strings.EqualFold(filter, "All Workspaces") {
		return true
	}
	return strings.EqualFold(strings.TrimSpace(categoryName), filter) ||
		(categoryID != "" && strings.EqualFold(strings.TrimSpace(categoryID), filter))
}

func dayInitial(weekday time.Weekday) string {
	switch weekday {
	case time.Monday:
		return "M"
	case time.Tuesday:
		return "T"
	case time.Wednesday:
		return "W"
	case time.Thursday:
		return "T"
	case time.Friday:
		return "F"
	case time.Saturday:
		return "S"
	default:
		return "S"
	}
}

func (s *StatsService) GetStats(categoryFilter string) (*models.StatsData, error) {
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

	now := time.Now().In(time.Local)
	todayStart := startOfDay(now)
	weekStart := todayStart.AddDate(0, 0, -6)
	todayEnd := todayStart.AddDate(0, 0, 1)

	weeklyWork := make([]int, 7)
	weeklyLabels := make([]string, 7)
	for i := 0; i < 7; i++ {
		d := weekStart.AddDate(0, 0, i)
		weeklyLabels[i] = dayInitial(d.Weekday())
	}

	addToWeekBucket := func(t time.Time) bool {
		day := startOfDay(t)
		if day.Before(weekStart) || !day.Before(todayEnd) {
			return false
		}
		idx := int(day.Sub(weekStart).Hours() / 24)
		if idx >= 0 && idx < 7 {
			weeklyWork[idx]++
			return true
		}
		return false
	}

	tasksCompleted := 0
	completedThisWeek := 0
	logsThisWeek := 0
	totalLogs := 0
	activeProjects := 0
	activeReminders := 0
	onTimeCount := 0
	missedCount := 0

	type milestoneCandidate struct {
		stat    models.MilestoneStat
		sortKey time.Time
		hasDate bool
	}
	var candidates []milestoneCandidate

	// 1. Reminders
	for _, r := range reminders {
		if !matchesWorkspaceFilter(categoryFilter, r.Category, "") {
			continue
		}
		isDone := strings.EqualFold(r.Status, "DONE") || strings.EqualFold(r.IsEnabled, "false")
		parsedTime, hasTime := parseStatsDate(r.ReminderTime)

		if isDone {
			tasksCompleted++
			onTimeCount++
			if hasTime && addToWeekBucket(parsedTime) {
				completedThisWeek++
			}
			continue
		}

		activeReminders++
		if hasTime && parsedTime.Before(now) {
			missedCount++
		} else {
			onTimeCount++
		}

		displayTitle := strings.TrimSpace(r.Title)
		if displayTitle == "" {
			displayTitle = "Reminder"
		}
		candidates = append(candidates, milestoneCandidate{
			stat: models.MilestoneStat{
				ID:       r.ID,
				Title:    displayTitle,
				Category: r.Category,
				Date:     r.ReminderTime,
				Kind:     "reminder",
				Status:   r.Status,
			},
			sortKey: parsedTime,
			hasDate: hasTime,
		})
	}

	// 2. Projects
	for _, p := range projects {
		if !matchesWorkspaceFilter(categoryFilter, p.Category, "") {
			continue
		}

		isCompleted := strings.EqualFold(p.Status, "Completed")
		isArchived := strings.EqualFold(p.Status, "Archived")

		for _, entry := range p.ProgressEntries {
			totalLogs++
			if entryTime, ok := parseStatsDate(entry.Date); ok {
				if addToWeekBucket(entryTime) {
					logsThisWeek++
				}
			}
		}

		if isCompleted {
			tasksCompleted++
			completedAt, hasComp := parseStatsDate(p.CompletedDate)
			targetAt, hasTarget := parseStatsDate(p.TargetDate)
			if hasComp && addToWeekBucket(completedAt) {
				completedThisWeek++
			}
			if hasTarget && hasComp && startOfDay(completedAt).After(startOfDay(targetAt)) {
				missedCount++
			} else {
				onTimeCount++
			}
			continue
		}

		if isArchived {
			continue
		}

		activeProjects++
		targetAt, hasTarget := parseStatsDate(p.TargetDate)
		if hasTarget && startOfDay(targetAt).Before(todayStart) {
			missedCount++
		} else {
			onTimeCount++
		}

		candidates = append(candidates, milestoneCandidate{
			stat: models.MilestoneStat{
				ID:       p.ID,
				Title:    p.Title,
				Category: p.Category,
				Date:     p.TargetDate,
				Kind:     "project",
				Status:   p.Status,
			},
			sortKey: targetAt,
			hasDate: hasTarget,
		})
	}

	// 3. Records (completed projects + archived work logs)
	for _, rec := range records {
		if !matchesWorkspaceFilter(categoryFilter, rec.Category, rec.CategoryID) {
			continue
		}

		tasksCompleted++

		completedRaw := rec.CompletedDate
		if strings.TrimSpace(completedRaw) == "" {
			completedRaw = rec.Date
		}
		completedAt, hasComp := parseStatsDate(completedRaw)
		if hasComp && addToWeekBucket(completedAt) {
			completedThisWeek++
		}

		targetAt, hasTarget := parseStatsDate(rec.TargetDate)
		if hasTarget && hasComp && startOfDay(completedAt).After(startOfDay(targetAt)) {
			missedCount++
		} else {
			onTimeCount++
		}

		for _, entry := range rec.Entries {
			totalLogs++
			if entryTime, ok := parseStatsDate(entry.Date); ok {
				if addToWeekBucket(entryTime) {
					logsThisWeek++
				}
			}
		}
	}

	sort.SliceStable(candidates, func(i, j int) bool {
		if candidates[i].hasDate != candidates[j].hasDate {
			return candidates[i].hasDate
		}
		if candidates[i].hasDate && !candidates[i].sortKey.Equal(candidates[j].sortKey) {
			return candidates[i].sortKey.Before(candidates[j].sortKey)
		}
		// Prefer projects before reminders when both lack dates or share same timestamp
		if candidates[i].stat.Kind != candidates[j].stat.Kind {
			return candidates[i].stat.Kind == "project"
		}
		return candidates[i].stat.Title < candidates[j].stat.Title
	})

	nextMilestones := make([]models.MilestoneStat, 0, len(candidates))
	limit := len(candidates)
	if limit > 8 {
		limit = 8
	}
	for i := 0; i < limit; i++ {
		nextMilestones = append(nextMilestones, candidates[i].stat)
	}

	onTimePct := 0
	missedPct := 0
	totalEvaluated := onTimeCount + missedCount
	if totalEvaluated > 0 {
		onTimePct = int(math.Round(float64(onTimeCount) * 100.0 / float64(totalEvaluated)))
		missedPct = 100 - onTimePct
	}

	return &models.StatsData{
		TasksCompleted:    tasksCompleted,
		CompletedThisWeek: completedThisWeek,
		SuccessRate:       onTimePct,
		HoursLogged:       logsThisWeek,
		LogsThisWeek:      logsThisWeek,
		TotalLogs:         totalLogs,
		ActiveProjects:    activeProjects,
		ActiveReminders:   activeReminders,
		WeeklyWork:        weeklyWork,
		WeeklyLabels:      weeklyLabels,
		OnTimeVsMissed: models.OnTimeVsMissed{
			OnTime:      onTimePct,
			Missed:      missedPct,
			OnTimeCount: onTimeCount,
			MissedCount: missedCount,
		},
		NextMilestones: nextMilestones,
	}, nil
}
