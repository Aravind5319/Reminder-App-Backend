package handlers

import (
	"encoding/json"
	"strings"
	"time"

	"openruntimes/handler/internal/appwrite"
	"openruntimes/handler/internal/config"
	"openruntimes/handler/internal/models"
	"openruntimes/handler/internal/responses"
	"openruntimes/handler/internal/services"
)

type RequestPayload struct {
	Action    string          `json:"action"`
	Payload   json.RawMessage `json:"payload"`
	UserID    string          `json:"userId,omitempty"`
	UserEmail string          `json:"userEmail,omitempty"`
}

type Router struct {
	Config            *config.Config
	RemindersService  *services.RemindersService
	TasksService      *services.TasksService
	ProjectsService   *services.ProjectsService
	RecordsService    *services.RecordsService
	PlansService      *services.PlansService
	NotesService      *services.NotesService
	IdeasService      *services.IdeasService
	AlarmsService     *services.AlarmsService
	DashboardService  *services.DashboardService
	StatsService      *services.StatsService
	CategoriesService *services.CategoriesService
	StorageService    *services.StorageService
	PushService       *services.PushService
}

func NewRouter(cfg *config.Config) *Router {
	client := appwrite.NewClient(cfg)
	db := appwrite.NewDatabases(client)
	st := appwrite.NewStorage(client)
	msg := appwrite.NewMessaging(client)
	usr := appwrite.NewUsers(client)
	
	return &Router{
		Config:            cfg,
		RemindersService:  services.NewRemindersService(cfg, db),
		TasksService:      services.NewTasksService(cfg, db),
		ProjectsService:   services.NewProjectsService(cfg, db),
		RecordsService:    services.NewRecordsService(cfg, db),
		PlansService:      services.NewPlansService(cfg, db),
		NotesService:      services.NewNotesService(cfg, db),
		IdeasService:      services.NewIdeasService(cfg, db),
		AlarmsService:     services.NewAlarmsService(cfg, db),
		DashboardService:  services.NewDashboardService(cfg, db),
		StatsService:      services.NewStatsService(cfg, db),
		CategoriesService: services.NewCategoriesService(cfg, db),
		StorageService:    services.NewStorageService(cfg, st),
		PushService:       services.NewPushService(cfg, msg, usr),
	}
}

type RequestContext struct {
	Trigger        string
	VerifiedUserID string
}

func (r *Router) Handle(reqBody string) responses.APIResponse {
	return r.HandleWithContext(reqBody, RequestContext{})
}

func (r *Router) HandleWithContext(reqBody string, authCtx RequestContext) responses.APIResponse {
	trigger := strings.ToLower(strings.TrimSpace(authCtx.Trigger))
	verifiedUID := strings.TrimSpace(authCtx.VerifiedUserID)

	if strings.TrimSpace(reqBody) == "" {
		// Only Appwrite scheduled/event triggers may run global cron alarm pushes without a user session.
		if trigger != "schedule" && trigger != "event" {
			return responses.Error("UNAUTHORIZED", "Scheduled trigger required for empty-body alarm execution")
		}
		cronRouter := r.withScope("", "", true)
		due, err := cronRouter.AlarmsService.ListDueAlarms()
		if err != nil {
			return responses.Error("DATABASE_ERROR", err.Error())
		}
		pushed, pushErr := cronRouter.PushService.NotifyDueAlarms(due, 10*time.Minute)
		res := map[string]interface{}{
			"due":    due,
			"pushed": pushed,
		}
		if pushErr != nil {
			res["pushError"] = pushErr.Error()
		}
		return responses.Success(res)
	}

	var req RequestPayload
	if err := json.Unmarshal([]byte(reqBody), &req); err != nil {
		return responses.Error("INVALID_REQUEST", "Failed to parse request JSON")
	}

	if req.Action == "" {
		return responses.Error("VALIDATION_ERROR", "Action is required")
	}

	if req.Action == "ping" {
		return responses.Success("pong")
	}

	if verifiedUID == "" {
		return responses.Error("UNAUTHORIZED", "Authenticated Appwrite user session is required")
	}

	verifiedEmail := ""
	if r.PushService != nil && r.PushService.Users != nil {
		if userDoc, err := r.PushService.Users.Get(verifiedUID); err == nil && userDoc != nil {
			verifiedEmail = strings.TrimSpace(userDoc.Email)
		}
	}

	// Ignore client-supplied userId/userEmail; enforce Appwrite-verified identity.
	req.UserID = verifiedUID
	req.UserEmail = verifiedEmail

	sr := r.withScope(verifiedUID, verifiedEmail, false)
	return sr.dispatch(req)
}

func (r *Router) withScope(userID, userEmail string, isSystemCron bool) *Router {
	scope := services.UserScope{
		UserID:       strings.TrimSpace(userID),
		UserEmail:    strings.TrimSpace(userEmail),
		IsSystemCron: isSystemCron,
	}

	remSvc := *r.RemindersService
	remSvc.Scope = scope
	taskSvc := *r.TasksService
	taskSvc.Scope = scope
	projSvc := *r.ProjectsService
	projSvc.Scope = scope
	recSvc := *r.RecordsService
	recSvc.Scope = scope
	planSvc := *r.PlansService
	planSvc.Scope = scope
	noteSvc := *r.NotesService
	noteSvc.Scope = scope
	ideaSvc := *r.IdeasService
	ideaSvc.Scope = scope
	catSvc := *r.CategoriesService
	catSvc.Scope = scope

	dashSvc := *r.DashboardService
	dashSvc.RemindersService = &remSvc
	dashSvc.ProjectsService = &projSvc
	dashSvc.RecordsService = &recSvc

	statsSvc := *r.StatsService
	statsSvc.RemindersService = &remSvc
	statsSvc.ProjectsService = &projSvc
	statsSvc.RecordsService = &recSvc

	alarmSvc := *r.AlarmsService
	alarmSvc.RemindersService = &remSvc
	alarmSvc.PlansService = &planSvc
	alarmSvc.ProjectsService = &projSvc

	return &Router{
		Config:            r.Config,
		RemindersService:  &remSvc,
		TasksService:      &taskSvc,
		ProjectsService:   &projSvc,
		RecordsService:    &recSvc,
		PlansService:      &planSvc,
		NotesService:      &noteSvc,
		IdeasService:      &ideaSvc,
		AlarmsService:     &alarmSvc,
		DashboardService:  &dashSvc,
		StatsService:      &statsSvc,
		CategoriesService: &catSvc,
		StorageService:    r.StorageService,
		PushService:       r.PushService,
	}
}

func (r *Router) dispatch(req RequestPayload) responses.APIResponse {
	switch req.Action {
	case "ping":
		return responses.Success("pong")
	case "categories.list":
		data, err := r.CategoriesService.ListCategories()
		if err != nil {
			return responses.Error("DATABASE_ERROR", err.Error())
		}
		return responses.Success(data)
	case "categories.create":
		var payload models.Category
		if err := json.Unmarshal(req.Payload, &payload); err != nil {
			return responses.Error("INVALID_PAYLOAD", "Failed to parse category payload")
		}
		data, err := r.CategoriesService.CreateCategory(payload)
		if err != nil {
			return responses.Error("DATABASE_ERROR", err.Error())
		}
		return responses.Success(data)
	case "categories.update":
		var payload models.Category
		if err := json.Unmarshal(req.Payload, &payload); err != nil || payload.ID == "" {
			return responses.Error("INVALID_PAYLOAD", "Category ID and payload are required")
		}
		data, err := r.CategoriesService.UpdateCategory(payload.ID, payload)
		if err != nil {
			return responses.Error("DATABASE_ERROR", err.Error())
		}
		return responses.Success(data)
	case "categories.delete":
		var payload struct {
			ID string `json:"id"`
		}
		if err := json.Unmarshal(req.Payload, &payload); err != nil || payload.ID == "" {
			return responses.Error("INVALID_PAYLOAD", "Category ID is required")
		}
		if err := r.CategoriesService.DeleteCategory(payload.ID); err != nil {
			return responses.Error("DATABASE_ERROR", err.Error())
		}
		return responses.Success(map[string]bool{"deleted": true})
	case "tasks.list":
		data, err := r.TasksService.ListTasks()
		if err != nil {
			return responses.Error("DATABASE_ERROR", err.Error())
		}
		return responses.Success(data)
	case "reminders.list":
		data, err := r.RemindersService.ListReminders()
		if err != nil {
			return responses.Error("DATABASE_ERROR", err.Error())
		}
		return responses.Success(data)
	case "reminders.get":
		var payload struct {
			ID string `json:"id"`
		}
		if err := json.Unmarshal(req.Payload, &payload); err != nil || payload.ID == "" {
			return responses.Error("INVALID_PAYLOAD", "Reminder ID is required")
		}
		data, err := r.RemindersService.GetReminder(payload.ID)
		if err != nil {
			return responses.Error("DATABASE_ERROR", err.Error())
		}
		return responses.Success(data)
	case "reminders.create":
		var payload models.Reminder
		if err := json.Unmarshal(req.Payload, &payload); err != nil {
			return responses.Error("INVALID_PAYLOAD", "Failed to parse reminder payload")
		}
		data, err := r.RemindersService.CreateReminder(payload)
		if err != nil {
			return responses.Error("DATABASE_ERROR", err.Error())
		}
		if data != nil {
			r.PushService.NotifyAlarmSync(req.UserID, req.UserEmail, "reminders.create", data.ID, data.TaskId)
		}
		return responses.Success(data)
	case "reminders.update":
		var payload map[string]interface{}
		if err := json.Unmarshal(req.Payload, &payload); err != nil {
			return responses.Error("INVALID_PAYLOAD", "Failed to parse update payload")
		}
		id, ok := payload["id"].(string)
		if !ok || id == "" {
			return responses.Error("INVALID_PAYLOAD", "Reminder ID is required")
		}
		delete(payload, "id") // Don't try to update the ID field
		data, err := r.RemindersService.UpdateReminder(id, payload)
		if err != nil {
			return responses.Error("DATABASE_ERROR", err.Error())
		}
		if data != nil {
			uid, uEmail := req.UserID, req.UserEmail
			if strings.TrimSpace(uid) == "" && strings.TrimSpace(uEmail) == "" {
				uid, uEmail = data.OwnerUserID, data.OwnerEmail
			}
			r.PushService.NotifyAlarmSync(uid, uEmail, "reminders.update", data.ID, data.TaskId)
		}
		return responses.Success(data)
	case "reminders.complete":
		var payload struct {
			ID string `json:"id"`
		}
		if err := json.Unmarshal(req.Payload, &payload); err != nil || payload.ID == "" {
			return responses.Error("INVALID_PAYLOAD", "Reminder ID is required")
		}
		updatePayload := map[string]interface{}{
			"isEnabled": "completed",
		}
		data, err := r.RemindersService.UpdateReminder(payload.ID, updatePayload)
		if err != nil {
			return responses.Error("DATABASE_ERROR", err.Error())
		}
		uid, uEmail := req.UserID, req.UserEmail
		if data != nil && strings.TrimSpace(uid) == "" && strings.TrimSpace(uEmail) == "" {
			uid, uEmail = data.OwnerUserID, data.OwnerEmail
		}
		r.PushService.NotifyAlarmSync(uid, uEmail, "reminders.complete", payload.ID, "")
		return responses.Success(data)
	case "reminders.delete":
		var payload struct {
			ID string `json:"id"`
		}
		if err := json.Unmarshal(req.Payload, &payload); err != nil || payload.ID == "" {
			return responses.Error("INVALID_PAYLOAD", "Reminder ID is required")
		}
		err := r.RemindersService.DeleteReminder(payload.ID)
		if err != nil {
			return responses.Error("DATABASE_ERROR", err.Error())
		}
		r.PushService.NotifyAlarmSync(req.UserID, req.UserEmail, "reminders.delete", payload.ID, "")
		return responses.Success(nil)
	case "projects.list":
		data, err := r.ProjectsService.ListProjects()
		if err != nil {
			return responses.Error("DATABASE_ERROR", err.Error())
		}
		return responses.Success(data)
	case "projects.create":
		var payload models.Project
		if err := json.Unmarshal(req.Payload, &payload); err != nil {
			return responses.Error("INVALID_PAYLOAD", "Failed to parse project payload")
		}
		data, err := r.ProjectsService.CreateProject(payload)
		if err != nil {
			return responses.Error("DATABASE_ERROR", err.Error())
		}
		return responses.Success(data)
	case "projects.get":
		var payload struct {
			ID string `json:"id"`
		}
		if err := json.Unmarshal(req.Payload, &payload); err != nil || payload.ID == "" {
			return responses.Error("INVALID_PAYLOAD", "Project ID is required")
		}
		data, err := r.ProjectsService.GetProject(payload.ID)
		if err != nil {
			return responses.Error("DATABASE_ERROR", err.Error())
		}
		return responses.Success(data)
	case "projects.update":
		var payload map[string]interface{}
		if err := json.Unmarshal(req.Payload, &payload); err != nil {
			return responses.Error("INVALID_PAYLOAD", "Failed to parse update payload")
		}
		id, ok := payload["id"].(string)
		if !ok || id == "" {
			return responses.Error("INVALID_PAYLOAD", "Project ID is required")
		}
		delete(payload, "id") // Don't try to update the ID field
		data, err := r.ProjectsService.UpdateProject(id, payload)
		if err != nil {
			return responses.Error("DATABASE_ERROR", err.Error())
		}
		if strings.EqualFold(data.Status, "Completed") {
			record, syncErr := r.RecordsService.UpsertRecordFromProject(data)
			if syncErr != nil {
				return responses.Error("DATABASE_ERROR", "Project updated but failed to move to records: "+syncErr.Error())
			}
			if delErr := r.ProjectsService.DeleteProject(id); delErr != nil {
				return responses.Error("DATABASE_ERROR", "Moved to records but failed to remove project: "+delErr.Error())
			}
			return responses.Success(map[string]interface{}{
				"id":             id,
				"movedToRecords": true,
				"recordId":       record.ID,
				"record":         record,
			})
		}
		return responses.Success(data)
	case "projects.complete":
		var payload struct {
			ID string `json:"id"`
		}
		if err := json.Unmarshal(req.Payload, &payload); err != nil || payload.ID == "" {
			return responses.Error("INVALID_PAYLOAD", "Project ID is required")
		}
		data, err := r.ProjectsService.UpdateProject(payload.ID, map[string]interface{}{
			"status":   "Completed",
			"progress": 100,
		})
		if err != nil {
			return responses.Error("DATABASE_ERROR", err.Error())
		}
		record, syncErr := r.RecordsService.UpsertRecordFromProject(data)
		if syncErr != nil {
			return responses.Error("DATABASE_ERROR", "Project completed but failed to save record: "+syncErr.Error())
		}
		if delErr := r.ProjectsService.DeleteProject(payload.ID); delErr != nil {
			return responses.Error("DATABASE_ERROR", "Record saved but failed to remove project: "+delErr.Error())
		}
		return responses.Success(map[string]interface{}{
			"id":             payload.ID,
			"movedToRecords": true,
			"recordId":       record.ID,
			"record":         record,
		})
	case "projects.archive":
		var payload struct {
			ID string `json:"id"`
		}
		if err := json.Unmarshal(req.Payload, &payload); err != nil || payload.ID == "" {
			return responses.Error("INVALID_PAYLOAD", "Project ID is required")
		}
		data, err := r.ProjectsService.UpdateProject(payload.ID, map[string]interface{}{
			"status": "Archived",
		})
		if err != nil {
			return responses.Error("DATABASE_ERROR", err.Error())
		}
		return responses.Success(data)
	case "projects.delete":
		var payload struct {
			ID string `json:"id"`
		}
		if err := json.Unmarshal(req.Payload, &payload); err != nil || payload.ID == "" {
			return responses.Error("INVALID_PAYLOAD", "Project ID is required")
		}
		if existing, getErr := r.ProjectsService.GetProject(payload.ID); getErr == nil && existing != nil {
			for _, docURL := range existing.Docs {
				if delErr := r.deleteStorageIfUnreferenced(docURL, payload.ID, ""); delErr != nil {
					return responses.Error("STORAGE_ERROR", delErr.Error())
				}
			}
		}
		if err := r.ProjectsService.DeleteProject(payload.ID); err != nil {
			return responses.Error("DATABASE_ERROR", err.Error())
		}
		return responses.Success(nil)
	case "projects.addProgress":
		var payload struct {
			ID          string   `json:"id"`
			Date        string   `json:"date"`
			Time        string   `json:"time"`
			Note        string   `json:"note"`
			Percent     *int     `json:"percent,omitempty"`
			Attachments []string `json:"attachments,omitempty"`
		}
		if err := json.Unmarshal(req.Payload, &payload); err != nil || payload.ID == "" || (strings.TrimSpace(payload.Note) == "" && len(payload.Attachments) == 0) {
			return responses.Error("INVALID_PAYLOAD", "Project ID and progress note or attachments are required")
		}
		data, err := r.ProjectsService.AddProgressEntry(payload.ID, models.ProgressEntry{
			Date:        payload.Date,
			Time:        payload.Time,
			Note:        payload.Note,
			Percent:     payload.Percent,
			Attachments: payload.Attachments,
		})
		if err != nil {
			return responses.Error("DATABASE_ERROR", err.Error())
		}
		return responses.Success(data)
	case "projects.deleteProgress":
		var payload struct {
			ID      string `json:"id"`
			EntryID string `json:"entryId"`
		}
		if err := json.Unmarshal(req.Payload, &payload); err != nil || payload.ID == "" || payload.EntryID == "" {
			return responses.Error("INVALID_PAYLOAD", "Project ID and entryId are required")
		}
		if existing, getErr := r.ProjectsService.GetProject(payload.ID); getErr == nil && existing != nil {
			orphaned := services.CollectOrphanedEntryDocs(existing, payload.EntryID)
			for _, u := range orphaned {
				if delErr := r.deleteStorageIfUnreferenced(u, payload.ID, ""); delErr != nil {
					return responses.Error("STORAGE_ERROR", delErr.Error())
				}
			}
		}
		data, err := r.ProjectsService.DeleteProgressEntry(payload.ID, payload.EntryID)
		if err != nil {
			return responses.Error("DATABASE_ERROR", err.Error())
		}
		return responses.Success(data)
	case "projects.addDoc":
		var payload struct {
			ID  string `json:"id"`
			URL string `json:"url"`
		}
		if err := json.Unmarshal(req.Payload, &payload); err != nil || payload.ID == "" || payload.URL == "" {
			return responses.Error("INVALID_PAYLOAD", "Project ID and document URL are required")
		}
		data, err := r.ProjectsService.AddDoc(payload.ID, payload.URL)
		if err != nil {
			return responses.Error("DATABASE_ERROR", err.Error())
		}
		return responses.Success(data)
	case "projects.removeDoc":
		var payload struct {
			ID  string `json:"id"`
			URL string `json:"url"`
		}
		if err := json.Unmarshal(req.Payload, &payload); err != nil || payload.ID == "" || payload.URL == "" {
			return responses.Error("INVALID_PAYLOAD", "Project ID and document URL are required")
		}
		if err := r.deleteStorageIfUnreferenced(payload.URL, payload.ID, ""); err != nil {
			return responses.Error("STORAGE_ERROR", err.Error())
		}
		data, err := r.ProjectsService.RemoveDoc(payload.ID, payload.URL)
		if err != nil {
			return responses.Error("DATABASE_ERROR", err.Error())
		}
		return responses.Success(data)
	case "storage.delete":
		var payload struct {
			FileID string `json:"fileId"`
			URL    string `json:"url"`
		}
		if err := json.Unmarshal(req.Payload, &payload); err != nil {
			return responses.Error("INVALID_PAYLOAD", "Invalid storage delete payload")
		}
		fileID := payload.FileID
		if fileID == "" && payload.URL != "" {
			fileID = r.StorageService.ExtractFileIDFromURL(payload.URL)
		}
		if fileID == "" {
			return responses.Error("INVALID_PAYLOAD", "fileId or valid storage url is required")
		}
		if err := r.StorageService.DeleteFile(fileID); err != nil {
			return responses.Error("STORAGE_ERROR", err.Error())
		}
		return responses.Success(map[string]interface{}{
			"deleted": true,
			"fileId":  fileID,
		})
	case "storage.upload":
		var payload struct {
			FileName   string `json:"fileName"`
			DataBase64 string `json:"dataBase64"`
		}
		if err := json.Unmarshal(req.Payload, &payload); err != nil || payload.DataBase64 == "" {
			return responses.Error("INVALID_PAYLOAD", "fileName and dataBase64 are required")
		}
		data, err := r.StorageService.UploadBase64File(payload.FileName, payload.DataBase64)
		if err != nil {
			return responses.Error("STORAGE_ERROR", err.Error())
		}
		return responses.Success(data)
	case "storage.getMeta":
		var payload struct {
			FileID string `json:"fileId"`
		}
		if err := json.Unmarshal(req.Payload, &payload); err != nil || payload.FileID == "" {
			return responses.Error("INVALID_PAYLOAD", "fileId is required")
		}
		data, err := r.StorageService.GetFileMeta(payload.FileID)
		if err != nil {
			return responses.Error("STORAGE_ERROR", err.Error())
		}
		return responses.Success(data)
	case "storage.getFileData":
		var payload struct {
			FileID string `json:"fileId"`
		}
		if err := json.Unmarshal(req.Payload, &payload); err != nil || payload.FileID == "" {
			return responses.Error("INVALID_PAYLOAD", "fileId is required")
		}
		data, err := r.StorageService.GetFileData(payload.FileID)
		if err != nil {
			return responses.Error("STORAGE_ERROR", err.Error())
		}
		return responses.Success(data)
	case "records.list":
		data, err := r.RecordsService.ListRecords()
		if err != nil {
			return responses.Error("DATABASE_ERROR", err.Error())
		}
		return responses.Success(data)
	case "records.get":
		var payload struct {
			ID string `json:"id"`
		}
		if err := json.Unmarshal(req.Payload, &payload); err != nil || payload.ID == "" {
			return responses.Error("INVALID_PAYLOAD", "Record ID is required")
		}
		data, err := r.RecordsService.GetRecord(payload.ID)
		if err != nil {
			return responses.Error("DATABASE_ERROR", err.Error())
		}
		return responses.Success(data)
	case "records.create":
		var payload models.RecordItem
		if err := json.Unmarshal(req.Payload, &payload); err != nil {
			return responses.Error("INVALID_PAYLOAD", "Failed to parse record payload")
		}
		data, err := r.RecordsService.CreateRecord(payload)
		if err != nil {
			return responses.Error("DATABASE_ERROR", err.Error())
		}
		return responses.Success(data)
	case "records.update":
		var payload map[string]interface{}
		if err := json.Unmarshal(req.Payload, &payload); err != nil {
			return responses.Error("INVALID_PAYLOAD", "Failed to parse record update payload")
		}
		id, _ := payload["id"].(string)
		if id == "" {
			return responses.Error("INVALID_PAYLOAD", "Record ID is required")
		}
		data, err := r.RecordsService.UpdateRecord(id, payload)
		if err != nil {
			return responses.Error("DATABASE_ERROR", err.Error())
		}
		return responses.Success(data)
	case "records.delete":
		var payload struct {
			ID string `json:"id"`
		}
		if err := json.Unmarshal(req.Payload, &payload); err != nil || payload.ID == "" {
			return responses.Error("INVALID_PAYLOAD", "Record ID is required")
		}
		if existing, getErr := r.RecordsService.GetRecord(payload.ID); getErr == nil && existing != nil {
			for _, docURL := range existing.Docs {
				if delErr := r.deleteStorageIfUnreferenced(docURL, "", payload.ID); delErr != nil {
					return responses.Error("STORAGE_ERROR", delErr.Error())
				}
			}
			if existing.Thumbnail != "" {
				if delErr := r.deleteStorageIfUnreferenced(existing.Thumbnail, "", payload.ID); delErr != nil {
					return responses.Error("STORAGE_ERROR", delErr.Error())
				}
			}
		}
		if err := r.RecordsService.DeleteRecord(payload.ID); err != nil {
			return responses.Error("DATABASE_ERROR", err.Error())
		}
		return responses.Success(nil)
	case "records.addEntry":
		var payload struct {
			ID          string   `json:"id"`
			Date        string   `json:"date,omitempty"`
			Time        string   `json:"time,omitempty"`
			Note        string   `json:"note"`
			Attachments []string `json:"attachments,omitempty"`
			Reactions   []string `json:"reactions,omitempty"`
		}
		if err := json.Unmarshal(req.Payload, &payload); err != nil || payload.ID == "" || (strings.TrimSpace(payload.Note) == "" && len(payload.Attachments) == 0) {
			return responses.Error("INVALID_PAYLOAD", "Record ID and note or attachments are required")
		}
		data, err := r.RecordsService.AddRecordEntry(payload.ID, models.RecordEntry{
			Date:        payload.Date,
			Time:        payload.Time,
			Note:        payload.Note,
			Attachments: payload.Attachments,
			Reactions:   payload.Reactions,
		})
		if err != nil {
			return responses.Error("DATABASE_ERROR", err.Error())
		}
		return responses.Success(data)
	case "records.deleteEntry":
		var payload struct {
			ID      string `json:"id"`
			EntryID string `json:"entryId"`
		}
		if err := json.Unmarshal(req.Payload, &payload); err != nil || payload.ID == "" || payload.EntryID == "" {
			return responses.Error("INVALID_PAYLOAD", "Record ID and entryId are required")
		}
		if existing, getErr := r.RecordsService.GetRecord(payload.ID); getErr == nil && existing != nil {
			orphaned := services.CollectOrphanedRecordDocs(existing, payload.EntryID)
			for _, u := range orphaned {
				if delErr := r.deleteStorageIfUnreferenced(u, "", payload.ID); delErr != nil {
					return responses.Error("STORAGE_ERROR", delErr.Error())
				}
			}
		}
		data, err := r.RecordsService.DeleteRecordEntry(payload.ID, payload.EntryID)
		if err != nil {
			return responses.Error("DATABASE_ERROR", err.Error())
		}
		return responses.Success(data)
	case "records.addDoc":
		var payload struct {
			ID  string `json:"id"`
			URL string `json:"url"`
		}
		if err := json.Unmarshal(req.Payload, &payload); err != nil || payload.ID == "" || payload.URL == "" {
			return responses.Error("INVALID_PAYLOAD", "Record ID and document URL are required")
		}
		data, err := r.RecordsService.AddDoc(payload.ID, payload.URL)
		if err != nil {
			return responses.Error("DATABASE_ERROR", err.Error())
		}
		return responses.Success(data)
	case "records.removeDoc":
		var payload struct {
			ID  string `json:"id"`
			URL string `json:"url"`
		}
		if err := json.Unmarshal(req.Payload, &payload); err != nil || payload.ID == "" || payload.URL == "" {
			return responses.Error("INVALID_PAYLOAD", "Record ID and document URL are required")
		}
		if err := r.deleteStorageIfUnreferenced(payload.URL, "", payload.ID); err != nil {
			return responses.Error("STORAGE_ERROR", err.Error())
		}
		data, err := r.RecordsService.RemoveDoc(payload.ID, payload.URL)
		if err != nil {
			return responses.Error("DATABASE_ERROR", err.Error())
		}
		return responses.Success(data)
	case "records.syncCompleted":
		projects, err := r.ProjectsService.ListProjects()
		if err != nil {
			return responses.Error("DATABASE_ERROR", err.Error())
		}
		synced := 0
		for i := range projects {
			if strings.EqualFold(projects[i].Status, "Completed") {
				if _, upsertErr := r.RecordsService.UpsertRecordFromProject(&projects[i]); upsertErr != nil {
					return responses.Error("DATABASE_ERROR", upsertErr.Error())
				}
				if delErr := r.ProjectsService.DeleteProject(projects[i].ID); delErr != nil {
					return responses.Error("DATABASE_ERROR", delErr.Error())
				}
				synced++
			}
		}
		records, err := r.RecordsService.ListRecords()
		if err != nil {
			return responses.Error("DATABASE_ERROR", err.Error())
		}
		return responses.Success(map[string]interface{}{
			"synced":  synced,
			"records": records,
		})
	case "records.moveToProject":
		var payload struct {
			ID string `json:"id"`
		}
		if err := json.Unmarshal(req.Payload, &payload); err != nil || payload.ID == "" {
			return responses.Error("INVALID_PAYLOAD", "Record ID is required")
		}
		project, err := r.RecordsService.MoveRecordToProject(payload.ID, r.ProjectsService)
		if err != nil {
			return responses.Error("DATABASE_ERROR", err.Error())
		}
		return responses.Success(map[string]interface{}{
			"movedToProjects": true,
			"project":         project,
		})
	case "dashboard.get":
		data, err := r.DashboardService.GetDashboardData()
		if err != nil {
			return responses.Error("DATABASE_ERROR", err.Error())
		}
		return responses.Success(data)
	case "stats.get":
		var payload struct {
			Category  string `json:"category"`
			Workspace string `json:"workspace"`
		}
		_ = json.Unmarshal(req.Payload, &payload)
		filter := strings.TrimSpace(payload.Category)
		if filter == "" {
			filter = strings.TrimSpace(payload.Workspace)
		}
		data, err := r.StatsService.GetStats(filter)
		if err != nil {
			return responses.Error("DATABASE_ERROR", err.Error())
		}
		return responses.Success(data)
	case "plans.list":
		data, err := r.PlansService.ListPlans()
		if err != nil {
			return responses.Error("DATABASE_ERROR", err.Error())
		}
		return responses.Success(data)
	case "plans.get":
		var payload struct {
			ID string `json:"id"`
		}
		if err := json.Unmarshal(req.Payload, &payload); err != nil || payload.ID == "" {
			return responses.Error("INVALID_PAYLOAD", "Plan ID is required")
		}
		data, err := r.PlansService.GetPlan(payload.ID)
		if err != nil {
			return responses.Error("DATABASE_ERROR", err.Error())
		}
		return responses.Success(data)
	case "plans.create":
		var payload models.Plan
		if err := json.Unmarshal(req.Payload, &payload); err != nil {
			return responses.Error("INVALID_PAYLOAD", "Failed to parse plan payload")
		}
		data, err := r.PlansService.CreatePlan(payload)
		if err != nil {
			return responses.Error("DATABASE_ERROR", err.Error())
		}
		if data != nil {
			r.PushService.NotifyAlarmSync(req.UserID, req.UserEmail, "plans.create", data.ID, data.Title)
		}
		return responses.Success(data)
	case "plans.update":
		var payload map[string]interface{}
		if err := json.Unmarshal(req.Payload, &payload); err != nil {
			return responses.Error("INVALID_PAYLOAD", "Failed to parse plan update payload")
		}
		id, _ := payload["id"].(string)
		if id == "" {
			return responses.Error("INVALID_PAYLOAD", "Plan ID is required")
		}
		data, err := r.PlansService.UpdatePlan(id, payload)
		if err != nil {
			return responses.Error("DATABASE_ERROR", err.Error())
		}
		if data != nil {
			uid, uEmail := req.UserID, req.UserEmail
			if strings.TrimSpace(uid) == "" && strings.TrimSpace(uEmail) == "" {
				uid, uEmail = data.OwnerUserID, data.OwnerEmail
			}
			r.PushService.NotifyAlarmSync(uid, uEmail, "plans.update", data.ID, data.Title)
		}
		return responses.Success(data)
	case "plans.toggleStep":
		var payload struct {
			PlanID string `json:"planId"`
			StepID string `json:"stepId"`
		}
		if err := json.Unmarshal(req.Payload, &payload); err != nil || payload.PlanID == "" || payload.StepID == "" {
			return responses.Error("INVALID_PAYLOAD", "planId and stepId are required")
		}
		data, err := r.PlansService.ToggleStep(payload.PlanID, payload.StepID)
		if err != nil {
			return responses.Error("DATABASE_ERROR", err.Error())
		}
		uid, uEmail := req.UserID, req.UserEmail
		if data != nil && strings.TrimSpace(uid) == "" && strings.TrimSpace(uEmail) == "" {
			uid, uEmail = data.OwnerUserID, data.OwnerEmail
		}
		r.PushService.NotifyAlarmSync(uid, uEmail, "plans.toggleStep", payload.PlanID, payload.StepID)
		return responses.Success(data)
	case "plans.delete":
		var payload struct {
			ID string `json:"id"`
		}
		if err := json.Unmarshal(req.Payload, &payload); err != nil || payload.ID == "" {
			return responses.Error("INVALID_PAYLOAD", "Plan ID is required")
		}
		if err := r.PlansService.DeletePlan(payload.ID); err != nil {
			return responses.Error("DATABASE_ERROR", err.Error())
		}
		r.PushService.NotifyAlarmSync(req.UserID, req.UserEmail, "plans.delete", payload.ID, "")
		return responses.Success(map[string]bool{"deleted": true})
	case "notes.list":
		data, err := r.NotesService.ListNotes()
		if err != nil {
			return responses.Error("DATABASE_ERROR", err.Error())
		}
		return responses.Success(data)
	case "notes.get":
		var payload struct {
			ID string `json:"id"`
		}
		if err := json.Unmarshal(req.Payload, &payload); err != nil || payload.ID == "" {
			return responses.Error("INVALID_PAYLOAD", "Note ID is required")
		}
		data, err := r.NotesService.GetNote(payload.ID)
		if err != nil {
			return responses.Error("DATABASE_ERROR", err.Error())
		}
		return responses.Success(data)
	case "notes.create":
		var payload models.NoteItem
		if err := json.Unmarshal(req.Payload, &payload); err != nil {
			return responses.Error("INVALID_PAYLOAD", "Failed to parse note payload")
		}
		data, err := r.NotesService.CreateNote(payload)
		if err != nil {
			return responses.Error("DATABASE_ERROR", err.Error())
		}
		return responses.Success(data)
	case "notes.update":
		var payload map[string]interface{}
		if err := json.Unmarshal(req.Payload, &payload); err != nil {
			return responses.Error("INVALID_PAYLOAD", "Failed to parse note update payload")
		}
		id, _ := payload["id"].(string)
		if id == "" {
			return responses.Error("INVALID_PAYLOAD", "Note ID is required")
		}
		data, err := r.NotesService.UpdateNote(id, payload)
		if err != nil {
			return responses.Error("DATABASE_ERROR", err.Error())
		}
		return responses.Success(data)
	case "notes.delete":
		var payload struct {
			ID string `json:"id"`
		}
		if err := json.Unmarshal(req.Payload, &payload); err != nil || payload.ID == "" {
			return responses.Error("INVALID_PAYLOAD", "Note ID is required")
		}
		if err := r.NotesService.DeleteNote(payload.ID); err != nil {
			return responses.Error("DATABASE_ERROR", err.Error())
		}
		return responses.Success(map[string]bool{"deleted": true})
	case "ideas.list":
		data, err := r.IdeasService.ListIdeas()
		if err != nil {
			return responses.Error("DATABASE_ERROR", err.Error())
		}
		return responses.Success(data)
	case "ideas.get":
		var payload struct {
			ID string `json:"id"`
		}
		if err := json.Unmarshal(req.Payload, &payload); err != nil || payload.ID == "" {
			return responses.Error("INVALID_PAYLOAD", "Idea ID is required")
		}
		data, err := r.IdeasService.GetIdea(payload.ID)
		if err != nil {
			return responses.Error("DATABASE_ERROR", err.Error())
		}
		return responses.Success(data)
	case "ideas.create":
		var payload models.IdeaItem
		if err := json.Unmarshal(req.Payload, &payload); err != nil {
			return responses.Error("INVALID_PAYLOAD", "Failed to parse idea payload")
		}
		data, err := r.IdeasService.CreateIdea(payload)
		if err != nil {
			return responses.Error("DATABASE_ERROR", err.Error())
		}
		return responses.Success(data)
	case "ideas.update":
		var payload map[string]interface{}
		if err := json.Unmarshal(req.Payload, &payload); err != nil {
			return responses.Error("INVALID_PAYLOAD", "Failed to parse idea update payload")
		}
		id, _ := payload["id"].(string)
		if id == "" {
			return responses.Error("INVALID_PAYLOAD", "Idea ID is required")
		}
		data, err := r.IdeasService.UpdateIdea(id, payload)
		if err != nil {
			return responses.Error("DATABASE_ERROR", err.Error())
		}
		return responses.Success(data)
	case "ideas.removeDoc":
		var payload struct {
			ID  string `json:"id"`
			URL string `json:"url"`
		}
		if err := json.Unmarshal(req.Payload, &payload); err != nil || payload.ID == "" || payload.URL == "" {
			return responses.Error("INVALID_PAYLOAD", "Idea id and url are required")
		}
		data, err := r.IdeasService.RemoveDoc(payload.ID, payload.URL)
		if err != nil {
			return responses.Error("DATABASE_ERROR", err.Error())
		}
		_ = r.deleteStorageIfUnreferencedForIdea(payload.URL, payload.ID)
		return responses.Success(data)
	case "ideas.delete":
		var payload struct {
			ID string `json:"id"`
		}
		if err := json.Unmarshal(req.Payload, &payload); err != nil || payload.ID == "" {
			return responses.Error("INVALID_PAYLOAD", "Idea ID is required")
		}
		if existing, getErr := r.IdeasService.GetIdea(payload.ID); getErr == nil && existing != nil {
			for _, docURL := range existing.Docs {
				_ = r.deleteStorageIfUnreferencedForIdea(docURL, payload.ID)
			}
			if existing.Thumbnail != "" {
				_ = r.deleteStorageIfUnreferencedForIdea(existing.Thumbnail, payload.ID)
			}
		}
		if err := r.IdeasService.DeleteIdea(payload.ID); err != nil {
			return responses.Error("DATABASE_ERROR", err.Error())
		}
		return responses.Success(map[string]bool{"deleted": true})
	case "alarms.listDue":
		data, err := r.AlarmsService.ListDueAlarms()
		if err != nil {
			return responses.Error("DATABASE_ERROR", err.Error())
		}
		return responses.Success(data)
	case "alarms.dismiss":
		var payload struct {
			Source   string `json:"source"`
			ID       string `json:"id"`
			ParentID string `json:"parentId"`
		}
		if err := json.Unmarshal(req.Payload, &payload); err != nil || payload.Source == "" || payload.ID == "" {
			return responses.Error("INVALID_PAYLOAD", "source and id are required")
		}
		if err := r.AlarmsService.DismissAlarm(payload.Source, payload.ID, payload.ParentID); err != nil {
			return responses.Error("DATABASE_ERROR", err.Error())
		}
		r.PushService.NotifyAlarmSync(req.UserID, req.UserEmail, "alarms.dismiss", payload.ID, payload.Source)
		return responses.Success(map[string]bool{"dismissed": true})
	case "push.test":
		var payload struct {
			TargetID string `json:"targetId"`
		}
		_ = json.Unmarshal(req.Payload, &payload)
		return responses.Success(r.PushService.SendTestPush(req.UserID, req.UserEmail, payload.TargetID))
	case "alarms.pushDue":
		due, err := r.AlarmsService.ListDueAlarms()
		if err != nil {
			return responses.Error("DATABASE_ERROR", err.Error())
		}
		pushed, pushErr := r.PushService.NotifyDueAlarms(due, 0)
		res := map[string]interface{}{
			"dueCount": len(due),
			"pushed":   pushed,
		}
		if pushErr != nil {
			res["pushError"] = pushErr.Error()
		}
		return responses.Success(res)
	default:
		return responses.Error("UNKNOWN_ACTION", "The requested action is not supported")
	}
}

func (r *Router) isURLReferencedInProjects(targetURL, skipProjectID string) bool {
	fileID := r.StorageService.ExtractFileIDFromURL(targetURL)
	if fileID == "" {
		return false
	}
	projects, err := r.ProjectsService.ListProjects()
	if err != nil {
		return false
	}
	for _, p := range projects {
		if p.ID == skipProjectID {
			continue
		}
		if r.StorageService.ExtractFileIDFromURL(p.Thumbnail) == fileID {
			return true
		}
		for _, d := range p.Docs {
			if r.StorageService.ExtractFileIDFromURL(d) == fileID {
				return true
			}
		}
	}
	return false
}

func (r *Router) isURLReferencedInRecords(targetURL, skipRecordID string) bool {
	fileID := r.StorageService.ExtractFileIDFromURL(targetURL)
	if fileID == "" {
		return false
	}
	records, err := r.RecordsService.ListRecords()
	if err != nil {
		return false
	}
	for _, rec := range records {
		if rec.ID == skipRecordID {
			continue
		}
		if r.StorageService.ExtractFileIDFromURL(rec.Thumbnail) == fileID {
			return true
		}
		for _, d := range rec.Docs {
			if r.StorageService.ExtractFileIDFromURL(d) == fileID {
				return true
			}
		}
		for _, entry := range rec.Entries {
			for _, att := range entry.Attachments {
				if r.StorageService.ExtractFileIDFromURL(att) == fileID {
					return true
				}
			}
		}
	}
	return false
}

func (r *Router) isURLReferencedInIdeas(targetURL, skipIdeaID string) bool {
	fileID := r.StorageService.ExtractFileIDFromURL(targetURL)
	if fileID == "" {
		return false
	}
	ideas, err := r.IdeasService.ListIdeas()
	if err != nil {
		return false
	}
	for _, idea := range ideas {
		if idea.ID == skipIdeaID {
			continue
		}
		if r.StorageService.ExtractFileIDFromURL(idea.Thumbnail) == fileID {
			return true
		}
		for _, d := range idea.Docs {
			if r.StorageService.ExtractFileIDFromURL(d) == fileID {
				return true
			}
		}
	}
	return false
}

func (r *Router) deleteStorageIfUnreferenced(rawURL, skipProjectID, skipRecordID string) error {
	if strings.TrimSpace(rawURL) == "" {
		return nil
	}
	if r.isURLReferencedInProjects(rawURL, skipProjectID) ||
		r.isURLReferencedInRecords(rawURL, skipRecordID) ||
		r.isURLReferencedInIdeas(rawURL, "") {
		return nil
	}
	return r.StorageService.DeleteFileByURL(rawURL)
}

func (r *Router) deleteStorageIfUnreferencedForIdea(rawURL, skipIdeaID string) error {
	if strings.TrimSpace(rawURL) == "" {
		return nil
	}
	if r.isURLReferencedInProjects(rawURL, "") ||
		r.isURLReferencedInRecords(rawURL, "") ||
		r.isURLReferencedInIdeas(rawURL, skipIdeaID) {
		return nil
	}
	return r.StorageService.DeleteFileByURL(rawURL)
}
