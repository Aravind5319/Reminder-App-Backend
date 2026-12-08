package services

import (
	"fmt"
	"strings"

	"openruntimes/handler/internal/config"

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

func (s *PushService) CollectPushTargetIDs(preferredTargetID string) ([]string, error) {
	if s.Users == nil {
		return nil, fmt.Errorf("users client unavailable")
	}

	seen := make(map[string]bool)
	var out []string

	if cleanPref := strings.TrimSpace(preferredTargetID); cleanPref != "" {
		seen[cleanPref] = true
		out = append(out, cleanPref)
	}

	userList, err := s.Users.List()
	if err != nil {
		return out, err
	}

	for _, u := range userList.Users {
		targetsResp, tErr := s.Users.ListTargets(u.Id)
		if tErr != nil || targetsResp == nil {
			continue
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

	return out, nil
}

// NotifyAlarmSync dispatches a best-effort high-priority FCM wake data payload
// to registered mobile targets so alarms created, snoozed, or turned off on PC
// immediately sync to Android's native AlarmManager even when closed/screen-off.
func (s *PushService) NotifyAlarmSync(event, entityID, title string) {
	if s.Messaging == nil {
		return
	}
	targetIDs, err := s.CollectPushTargetIDs("")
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

func (s *PushService) SendTestPush(preferredTargetID string) PushTestResult {
	targetIDs, collectErr := s.CollectPushTargetIDs(preferredTargetID)
	res := PushTestResult{
		TargetCount: len(targetIDs),
		TargetIDs:   targetIDs,
	}
	if len(targetIDs) == 0 {
		if collectErr != nil {
			res.Error = fmt.Sprintf("Failed to query user push targets (verify API Key has users.read): %v", collectErr)
		} else {
			res.Error = "No active Android FCM push target registered yet. Open & sign in on the Android APK first."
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
