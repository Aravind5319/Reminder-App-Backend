package services

import (
	"fmt"
	"strings"
	"time"

	"openruntimes/handler/internal/config"
	"openruntimes/handler/internal/models"

	"github.com/appwrite/sdk-for-go/messaging"
	"github.com/appwrite/sdk-for-go/users"
)

type PushService struct {
	Config    *config.Config
	Messaging *messaging.Messaging
	Users     *users.Users
}

type PushTestResult struct {
	TargetCount int      `json:"targetCount"`
	TargetIDs   []string `json:"targetIds"`
	MessageID   string   `json:"messageId,omitempty"`
	Sent        bool     `json:"sent"`
	Error       string   `json:"error,omitempty"`
}

func NewPushService(cfg *config.Config, msg *messaging.Messaging, usr *users.Users) *PushService {
	return &PushService{
		Config:    cfg,
		Messaging: msg,
		Users:     usr,
	}
}

func (s *PushService) CollectPushTargetIDs(userID, userEmail, preferredTargetID string) ([]string, error) {
	if s.Users == nil {
		return nil, fmt.Errorf("users client unavailable")
	}

	seen := make(map[string]bool)
	var out []string

	appendUserTargets := func(uid string) {
		targetsResp, tErr := s.Users.ListTargets(uid)
		if tErr != nil || targetsResp == nil {
			return
		}
		for _, t := range targetsResp.Targets {
			if t.Expired || !strings.EqualFold(t.ProviderType, "push") {
				continue
			}
			if s.Config.FCMProviderID != "" && t.ProviderId != "" && t.ProviderId != s.Config.FCMProviderID {
				continue
			}
			if !seen[t.Id] {
				seen[t.Id] = true
				out = append(out, t.Id)
			}
		}
	}

	if cleanPref := strings.TrimSpace(preferredTargetID); cleanPref != "" {
		seen[cleanPref] = true
		out = append(out, cleanPref)
	}

	cleanUID := strings.TrimSpace(userID)
	cleanEmail := strings.TrimSpace(userEmail)

	if cleanUID != "" {
		appendUserTargets(cleanUID)
		return out, nil
	}

	// Never broadcast to every user in Appwrite Auth when no owner is specified.
	if cleanEmail == "" {
		return out, nil
	}

	userList, err := s.Users.List()
	if err != nil {
		return out, err
	}

	for _, u := range userList.Users {
		if !strings.EqualFold(strings.TrimSpace(u.Email), cleanEmail) {
			continue
		}
		appendUserTargets(u.Id)
	}

	return out, nil
}

// NotifyAlarmSync dispatches a best-effort high-priority FCM wake data payload
// to ALL registered targets (Android phones + Web browsers) belonging to the user.
func (s *PushService) NotifyAlarmSync(userID, userEmail, event, entityID, title string) {
	if s.Messaging == nil {
		return
	}
	targetIDs, err := s.CollectPushTargetIDs(userID, userEmail, "")
	if err != nil || len(targetIDs) == 0 {
		return
	}

	dataPayload := map[string]interface{}{
		"nexusSync": "1",
		"event":     event,
		"entityId":  entityID,
		"title":     title,
	}

	_, _ = s.Messaging.CreatePush(
		"unique()",
		s.Messaging.WithCreatePushTargets(targetIDs),
		s.Messaging.WithCreatePushData(dataPayload),
		s.Messaging.WithCreatePushPriority("high"),
		s.Messaging.WithCreatePushContentAvailable(true),
	)
}

func (s *PushService) SendTestPush(userID, userEmail, preferredTargetID string) PushTestResult {
	targetIDs, collectErr := s.CollectPushTargetIDs(userID, userEmail, preferredTargetID)
	res := PushTestResult{
		TargetCount: len(targetIDs),
		TargetIDs:   targetIDs,
	}
	if len(targetIDs) == 0 {
		if collectErr != nil {
			res.Error = fmt.Sprintf("Failed to query user push targets (verify API Key has users.read & targets.read): %v", collectErr)
		} else {
			res.Error = "No active FCM push target registered yet for this account. Allow notifications on PC Web or sign in on the Android APK."
		}
		return res
	}

	msg, err := s.Messaging.CreatePush(
		"unique()",
		s.Messaging.WithCreatePushTargets(targetIDs),
		s.Messaging.WithCreatePushTitle("NEXUS Push Connected"),
		s.Messaging.WithCreatePushBody("FCM instant background sync is active for this device."),
		s.Messaging.WithCreatePushData(map[string]interface{}{
			"nexusSync":     "1",
			"nexusTestPush": "1",
			"event":         "push.test",
		}),
		s.Messaging.WithCreatePushPriority("high"),
		s.Messaging.WithCreatePushContentAvailable(true),
	)
	if err != nil {
		res.Error = err.Error()
		return res
	}
	res.Sent = true
	if msg != nil {
		res.MessageID = msg.Id
	}
	return res
}

// NotifyDueAlarms sends visible high-priority FCM push notifications for due reminders,
// plan milestones, and project deadlines to all registered targets (Android + Web).
// If recentWindow > 0, only items whose DueAt is within recentWindow of now are pushed
// so periodic cron runs do not repeatedly notify for older un-dismissed items.
func (s *PushService) NotifyDueAlarms(due []models.DueAlarm, recentWindow time.Duration) (int, error) {
	if s.Messaging == nil || len(due) == 0 {
		return 0, nil
	}

	now := time.Now()
	sentCount := 0
	var lastErr error
	targetCache := make(map[string][]string)

	for _, item := range due {
		if recentWindow > 0 && strings.TrimSpace(item.DueAt) != "" {
			if parsedDue, pErr := time.Parse(time.RFC3339, item.DueAt); pErr == nil {
				age := now.Sub(parsedDue)
				if age < -1*time.Minute || age > recentWindow {
					continue
				}
			}
		}

		ownerUID := strings.TrimSpace(item.OwnerUserID)
		ownerEmail := strings.TrimSpace(item.OwnerEmail)
		if ownerUID == "" && ownerEmail == "" {
			continue
		}

		cacheKey := ownerUID + "|" + strings.ToLower(ownerEmail)
		targetIDs, cached := targetCache[cacheKey]
		if !cached {
			ids, collectErr := s.CollectPushTargetIDs(ownerUID, ownerEmail, "")
			if collectErr != nil {
				lastErr = collectErr
				continue
			}
			targetIDs = ids
			targetCache[cacheKey] = targetIDs
		}
		if len(targetIDs) == 0 {
			continue
		}

		title := strings.TrimSpace(item.Title)
		if title == "" {
			title = "NEXUS Reminder"
		}
		prefix := "REMINDER"
		targetRoute := "/reminders"
		switch item.Source {
		case "planStep":
			prefix = "PLAN MILESTONE"
			targetRoute = "/plans"
		case "project":
			prefix = "PROJECT DEADLINE"
			targetRoute = "/projects"
		}
		fullTitle := fmt.Sprintf("%s: %s", prefix, title)

		body := "Scheduled reminder/milestone is due now."
		if strings.TrimSpace(item.ScheduleLabel) != "" {
			body = fmt.Sprintf("Scheduled: %s", strings.TrimSpace(item.ScheduleLabel))
			if strings.TrimSpace(item.Category) != "" {
				body = fmt.Sprintf("%s · %s", body, strings.TrimSpace(item.Category))
			}
		} else if strings.TrimSpace(item.Category) != "" {
			body = fmt.Sprintf("Workspace: %s · Due now", strings.TrimSpace(item.Category))
		}

		_, pushErr := s.Messaging.CreatePush(
			"unique()",
			s.Messaging.WithCreatePushTargets(targetIDs),
			s.Messaging.WithCreatePushTitle(fullTitle),
			s.Messaging.WithCreatePushBody(body),
			s.Messaging.WithCreatePushData(map[string]interface{}{
				"nexusSync":   "1",
				"event":       "alarms.due",
				"source":      item.Source,
				"entityId":    item.SourceID,
				"alarmId":     item.ID,
				"title":       item.Title,
				"targetRoute": targetRoute,
			}),
			s.Messaging.WithCreatePushPriority("high"),
			s.Messaging.WithCreatePushContentAvailable(true),
		)
		if pushErr != nil {
			lastErr = pushErr
		} else {
			sentCount++
		}
	}

	return sentCount, lastErr
}
