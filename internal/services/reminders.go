package services

import (
	"fmt"
	"strings"
	"openruntimes/handler/internal/config"
	"openruntimes/handler/internal/models"

	"github.com/appwrite/sdk-for-go/databases"
)

type RemindersService struct {
	Config    *config.Config
	Databases *databases.Databases
	Scope     UserScope
}

func NewRemindersService(cfg *config.Config, db *databases.Databases) *RemindersService {
	return &RemindersService{
		Config:    cfg,
		Databases: db,
	}
}

func enrichReminderTarget(r *models.Reminder, projectMap map[string]struct{ title, category string }) {
	raw := strings.TrimSpace(r.TaskId)
	if strings.HasPrefix(raw, "cat:") {
		rest := strings.TrimPrefix(raw, "cat:")
		parts := strings.SplitN(rest, "|", 2)
		catName := strings.TrimSpace(parts[0])
		title := ""
		if len(parts) > 1 {
			title = strings.TrimSpace(parts[1])
		}
		if title == "" {
			title = catName
		}
		if catName != "" && !strings.EqualFold(catName, "Standalone") {
			r.Category = catName
		}
		if r.Title == "" {
			r.Title = title
		}
		return
	}
	if strings.HasPrefix(raw, "proj:") {
		rest := strings.TrimPrefix(raw, "proj:")
		parts := strings.SplitN(rest, "|", 2)
		projID := strings.TrimSpace(parts[0])
		title := ""
		if len(parts) > 1 {
			title = strings.TrimSpace(parts[1])
		}
		r.ProjectID = projID
		if projectMap != nil {
			if info, ok := projectMap[projID]; ok {
				if title == "" {
					title = info.title
				}
				if r.Category == "" && info.category != "" && !strings.EqualFold(info.category, "Standalone") {
					r.Category = info.category
				}
			}
		}
		if r.Title == "" && title != "" {
			r.Title = title
		}
	}
}

func (s *RemindersService) ListReminders() ([]models.Reminder, error) {
	// Query Appwrite reminders collection
	response, err := s.Databases.ListDocuments(
		s.Config.DatabaseID,
		s.Config.ColReminders,
	)
	if err != nil {
		return nil, err
	}

	var customList struct {
		Documents []models.Reminder `json:"documents"`
	}
	if err := response.Decode(&customList); err != nil {
		return nil, fmt.Errorf("failed to decode list: %w", err)
	}

	if customList.Documents == nil {
		customList.Documents = []models.Reminder{}
	}

	for i := range customList.Documents {
		customList.Documents[i].ID = response.Documents[i].Id
		if i < len(response.Documents) {
			uid, legacyEmail := ExtractDocumentOwner(response.Documents[i].Permissions)
			customList.Documents[i].OwnerUserID = uid
			customList.Documents[i].OwnerEmail = legacyEmail
		}
	}

	// Best-effort enrichment from projects & tasks collections
	projectMap := make(map[string]struct{ title, category string })
	if s.Config.ColProjects != "" && len(customList.Documents) > 0 {
		if projResp, err := s.Databases.ListDocuments(s.Config.DatabaseID, s.Config.ColProjects); err == nil {
			var projDocs struct {
				Documents []struct {
					Name       string `json:"name"`
					Title      string `json:"title"`
					Category   string `json:"category"`
					CategoryID string `json:"categoryId"`
				} `json:"documents"`
			}
			if err := projResp.Decode(&projDocs); err == nil {
				for i, p := range projDocs.Documents {
					title := strings.TrimSpace(p.Name)
					if title == "" {
						title = strings.TrimSpace(p.Title)
					}
					cat := strings.TrimSpace(p.CategoryID)
					if cat == "" {
						cat = strings.TrimSpace(p.Category)
					}
					projectMap[projResp.Documents[i].Id] = struct{ title, category string }{title: title, category: cat}
				}
			}
		}
	}

	for i := range customList.Documents {
		enrichReminderTarget(&customList.Documents[i], projectMap)
	}

	// Best-effort enrichment from tasks collection if taskId references a task document
	if s.Config.ColTasks != "" && len(customList.Documents) > 0 {
		if tasksResp, err := s.Databases.ListDocuments(s.Config.DatabaseID, s.Config.ColTasks); err == nil {
			var taskDocs struct {
				Documents []struct {
					Title      string `json:"title"`
					Name       string `json:"name"`
					Category   string `json:"category"`
					CategoryID string `json:"categoryId"`
					Status     string `json:"status"`
				} `json:"documents"`
			}
			if err := tasksResp.Decode(&taskDocs); err == nil {
				taskMap := make(map[string]struct {
					title    string
					category string
					status   string
				}, len(taskDocs.Documents))
				for i, t := range taskDocs.Documents {
					title := t.Title
					if title == "" {
						title = t.Name
					}
					category := t.Category
					if category == "" {
						category = t.CategoryID
					}
					taskMap[tasksResp.Documents[i].Id] = struct {
						title    string
						category string
						status   string
					}{title: title, category: category, status: t.Status}
				}
				for i := range customList.Documents {
					if info, ok := taskMap[customList.Documents[i].TaskId]; ok {
						if customList.Documents[i].Title == "" {
							customList.Documents[i].Title = info.title
						}
						if customList.Documents[i].Category == "" {
							customList.Documents[i].Category = info.category
						}
						if customList.Documents[i].Status == "" {
							customList.Documents[i].Status = info.status
						}
					}
				}
			}
		}
	}

	filtered := make([]models.Reminder, 0, len(customList.Documents))
	for i := range customList.Documents {
		if i < len(response.Documents) && !DocBelongsToUser(response.Documents[i].Permissions, s.Scope) {
			continue
		}
		filtered = append(filtered, customList.Documents[i])
	}

	return filtered, nil
}

func (s *RemindersService) GetReminder(id string) (*models.Reminder, error) {
	doc, err := s.Databases.GetDocument(
		s.Config.DatabaseID,
		s.Config.ColReminders,
		id,
	)
	if err != nil {
		return nil, err
	}

	var reminder models.Reminder
	if err := doc.Decode(&reminder); err != nil {
		return nil, fmt.Errorf("failed to decode reminder: %w", err)
	}
	reminder.ID = doc.Id
	reminder.OwnerUserID, reminder.OwnerEmail = ExtractDocumentOwner(doc.Permissions)
	enrichReminderTarget(&reminder, nil)
	return &reminder, nil
}

func (s *RemindersService) CreateReminder(req models.Reminder) (*models.Reminder, error) {
	reminderType := req.Type
	if reminderType == "" {
		reminderType = "Notification"
	}
	isEnabled := req.IsEnabled
	if isEnabled == "" {
		isEnabled = "true"
	}

	data := map[string]interface{}{
		"taskId":       req.TaskId,
		"reminderTime": req.ReminderTime,
		"type":         reminderType,
		"isEnabled":    isEnabled,
	}
	if req.List != "" {
		data["list"] = req.List
	}

	doc, err := s.Databases.CreateDocument(
		s.Config.DatabaseID,
		s.Config.ColReminders,
		"unique()",
		data,
		CreateDocOptions(s.Databases, s.Scope.UserID)...,
	)
	if err != nil {
		return nil, err
	}

	var newReminder models.Reminder
	if err := doc.Decode(&newReminder); err == nil {
		newReminder.ID = doc.Id
		newReminder.OwnerUserID, newReminder.OwnerEmail = ExtractDocumentOwner(doc.Permissions)
		enrichReminderTarget(&newReminder, nil)
		return &newReminder, nil
	}
	return nil, fmt.Errorf("failed to decode newly created reminder: %v", err)
}

func (s *RemindersService) UpdateReminder(id string, req map[string]interface{}) (*models.Reminder, error) {
	allowedKeys := map[string]bool{
		"taskId":       true,
		"reminderTime": true,
		"type":         true,
		"isEnabled":    true,
		"list":         true,
	}

	updateData := make(map[string]interface{})
	for k, v := range req {
		if allowedKeys[k] {
			updateData[k] = v
		}
	}

	doc, err := s.Databases.UpdateDocument(
		s.Config.DatabaseID,
		s.Config.ColReminders,
		id,
		s.Databases.WithUpdateDocumentData(updateData),
	)
	if err != nil {
		return nil, err
	}

	var updatedReminder models.Reminder
	if err := doc.Decode(&updatedReminder); err == nil {
		updatedReminder.ID = doc.Id
		updatedReminder.OwnerUserID, updatedReminder.OwnerEmail = ExtractDocumentOwner(doc.Permissions)
		enrichReminderTarget(&updatedReminder, nil)
		return &updatedReminder, nil
	}
	return nil, fmt.Errorf("failed to decode updated reminder: %v", err)
}

func (s *RemindersService) DeleteReminder(id string) error {
	_, err := s.Databases.DeleteDocument(
		s.Config.DatabaseID,
		s.Config.ColReminders,
		id,
	)
	return err
}
