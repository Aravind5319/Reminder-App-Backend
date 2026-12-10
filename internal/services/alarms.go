package services

import (
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	"openruntimes/handler/internal/config"
	"openruntimes/handler/internal/models"

	"github.com/appwrite/sdk-for-go/databases"
)

type AlarmsService struct {
	Config           *config.Config
	Databases        *databases.Databases
	RemindersService *RemindersService
	PlansService     *PlansService
	ProjectsService  *ProjectsService
}

func NewAlarmsService(cfg *config.Config, db *databases.Databases) *AlarmsService {
	return &AlarmsService{
		Config:           cfg,
		Databases:        db,
		RemindersService: NewRemindersService(cfg, db),
		PlansService:     NewPlansService(cfg, db),
		ProjectsService:  NewProjectsService(cfg, db),
	}
}

func parseUntimedClockToday(reminderTime string, now time.Time) (dueAt time.Time, match bool, label string) {
	trimmed := strings.TrimSpace(reminderTime)
	if !strings.HasPrefix(trimmed, "UNTIMED|") {
		return time.Time{}, false, ""
	}
	parts := strings.Split(trimmed, "|")
	if len(parts) < 2 {
		return time.Time{}, false, ""
	}
	mode := parts[1]
	timeStr := "09:00"
	if mode == "daily" && len(parts) >= 3 && strings.TrimSpace(parts[2]) != "" {
		timeStr = strings.TrimSpace(parts[2])
	} else if mode == "weekly" && len(parts) >= 4 {
		daysCSV := parts[2]
		dayNames := []string{"Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"}
		todayShort := dayNames[now.Weekday()]
		matchedDay := false
		for _, d := range strings.Split(daysCSV, ",") {
			if strings.EqualFold(strings.TrimSpace(d), todayShort) {
				matchedDay = true
				break
			}
		}
		if !matchedDay {
			return time.Time{}, false, ""
		}
		if strings.TrimSpace(parts[3]) != "" {
			timeStr = strings.TrimSpace(parts[3])
		}
	} else {
		return time.Time{}, false, ""
	}

	hhmm := strings.Split(timeStr, ":")
	if len(hhmm) != 2 {
		return time.Time{}, false, ""
	}
	hh, err1 := strconv.Atoi(hhmm[0])
	mm, err2 := strconv.Atoi(hhmm[1])
	if err1 != nil || err2 != nil {
		return time.Time{}, false, ""
	}

	scheduled := time.Date(now.Year(), now.Month(), now.Day(), hh, mm, 0, 0, now.Location())
	return scheduled, !scheduled.After(now), fmt.Sprintf("Daily %s", timeStr)
}

func parsePlanStepClock(dateStr, timeStr string, loc *time.Location) (time.Time, bool) {
	parsed, ok := parseStatsDate(dateStr)
	if !ok {
		return time.Time{}, false
	}
	hh, mm, ss := 23, 59, 59
	if parts := strings.Split(strings.TrimSpace(timeStr), ":"); len(parts) == 2 {
		if h, err1 := strconv.Atoi(parts[0]); err1 == nil {
			if m, err2 := strconv.Atoi(parts[1]); err2 == nil {
				hh, mm, ss = h, m, 0
			}
		}
	}
	return time.Date(parsed.Year(), parsed.Month(), parsed.Day(), hh, mm, ss, 0, loc), true
}

func resolveDefaultLocation() *time.Location {
	if tz := strings.TrimSpace(os.Getenv("TZ")); tz != "" {
		if loc, err := time.LoadLocation(tz); err == nil {
			return loc
		}
	}
	if ist, err := time.LoadLocation("Asia/Kolkata"); err == nil {
		return ist
	}
	return time.FixedZone("IST", 5*3600+30*60)
}

func (s *AlarmsService) ListDueAlarms() ([]models.DueAlarm, error) {
	now := time.Now().In(resolveDefaultLocation())
	todayStart := startOfDay(now)

	type alarmEntry struct {
		alarm  models.DueAlarm
		sortAt time.Time
	}
	var entries []alarmEntry

	// 1. Enabled Alarm reminders
	if reminders, err := s.RemindersService.ListReminders(); err == nil {
		for _, r := range reminders {
			isDone := strings.EqualFold(r.IsEnabled, "completed") ||
				strings.EqualFold(r.IsEnabled, "false") ||
				r.IsEnabled == "0" ||
				strings.EqualFold(r.Status, "DONE")
			if isDone {
				continue
			}
			typeLower := strings.ToLower(strings.TrimSpace(r.Type))
			if typeLower == "none" || typeLower == "off" {
				continue
			}

			title := strings.TrimSpace(r.Title)
			if title == "" {
				title = strings.TrimSpace(r.TaskId)
			}
			if title == "" {
				title = "Alarm Reminder"
			}

			if dueAt, matched, label := parseUntimedClockToday(r.ReminderTime, now); matched {
				entries = append(entries, alarmEntry{
					alarm: models.DueAlarm{
						ID:            fmt.Sprintf("rem-%s-%s", r.ID, now.Format("2006-01-02")),
						Source:        "reminder",
						SourceID:      r.ID,
						Title:         title,
						ScheduleLabel: label,
						DueAt:         dueAt.Format(time.RFC3339),
						Category:      r.Category,
						IsRecurring:   true,
					},
					sortAt: dueAt,
				})
				continue
			}

			if parsed, ok := parseStatsDate(r.ReminderTime); ok && !parsed.After(now) {
				entries = append(entries, alarmEntry{
					alarm: models.DueAlarm{
						ID:            fmt.Sprintf("rem-%s", r.ID),
						Source:        "reminder",
						SourceID:      r.ID,
						Title:         title,
						ScheduleLabel: parsed.Format("Jan 02 · 15:04"),
						DueAt:         parsed.Format(time.RFC3339),
						Category:      r.Category,
						IsRecurring:   false,
					},
					sortAt: parsed,
				})
			}
		}
	}

	// 2. Overdue/due Plan Steps
	if plans, err := s.PlansService.ListPlans(); err == nil {
		for _, p := range plans {
			if strings.EqualFold(p.Status, "Completed") {
				continue
			}
			for _, st := range p.Steps {
				if st.Completed {
					continue
				}
				if dueAt, ok := parsePlanStepClock(st.Date, st.Time, now.Location()); ok && !dueAt.After(now) {
					entries = append(entries, alarmEntry{
						alarm: models.DueAlarm{
							ID:            fmt.Sprintf("planstep-%s-%s", p.ID, st.ID),
							Source:        "planStep",
							SourceID:      st.ID,
							ParentID:      p.ID,
							Title:         fmt.Sprintf("%s (%s)", st.Title, p.Title),
							ScheduleLabel: dueAt.Format("Jan 02 · 15:04"),
							DueAt:         dueAt.Format(time.RFC3339),
							Category:      p.Category,
							IsRecurring:   false,
						},
						sortAt: dueAt,
					})
				}
			}
		}
	}

	// 3. Project Target Deadlines due today or overdue
	if projects, err := s.ProjectsService.ListProjects(); err == nil {
		for _, proj := range projects {
			if strings.EqualFold(proj.Status, "Completed") || strings.EqualFold(proj.Status, "Archived") {
				continue
			}
			if targetAt, ok := parseStatsDate(proj.TargetDate); ok {
				targetDay := startOfDay(targetAt)
				if !targetDay.After(todayStart) {
					entries = append(entries, alarmEntry{
						alarm: models.DueAlarm{
							ID:            fmt.Sprintf("proj-%s-%s", proj.ID, targetDay.Format("2006-01-02")),
							Source:        "project",
							SourceID:      proj.ID,
							Title:         fmt.Sprintf("Project Deadline: %s", proj.Title),
							ScheduleLabel: targetDay.Format("Target Jan 02, 2006"),
							DueAt:         targetDay.Format(time.RFC3339),
							Category:      proj.Category,
							IsRecurring:   false,
						},
						sortAt: targetDay,
					})
				}
			}
		}
	}

	sort.SliceStable(entries, func(i, j int) bool {
		return entries[i].sortAt.After(entries[j].sortAt)
	})

	out := make([]models.DueAlarm, 0, len(entries))
	for _, e := range entries {
		out = append(out, e.alarm)
	}
	return out, nil
}

func (s *AlarmsService) DismissAlarm(source, id, parentID string) error {
	switch source {
	case "reminder":
		_, err := s.RemindersService.UpdateReminder(id, map[string]interface{}{
			"isEnabled": "completed",
		})
		return err
	case "planStep":
		if parentID == "" || id == "" {
			return fmt.Errorf("parentId and id required for planStep dismissal")
		}
		_, err := s.PlansService.ToggleStep(parentID, id)
		return err
	default:
		return nil
	}
}
