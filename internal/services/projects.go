package services

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"openruntimes/handler/internal/config"
	"openruntimes/handler/internal/models"

	"github.com/appwrite/sdk-for-go/databases"
)

type ProjectsService struct {
	Config    *config.Config
	Databases *databases.Databases
	Scope     UserScope
}

func NewProjectsService(cfg *config.Config, db *databases.Databases) *ProjectsService {
	return &ProjectsService{
		Config:    cfg,
		Databases: db,
	}
}

type storedProgressPayload struct {
	Percent int                    `json:"percent"`
	Entries []models.ProgressEntry `json:"entries"`
}

func clampPercent(p int) int {
	if p < 0 {
		return 0
	}
	if p > 100 {
		return 100
	}
	return p
}

func parseStoredProgress(raw string) (int, []models.ProgressEntry) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return 0, []models.ProgressEntry{}
	}

	if strings.HasPrefix(trimmed, "{") {
		var payload storedProgressPayload
		if err := json.Unmarshal([]byte(trimmed), &payload); err == nil {
			entries := payload.Entries
			if entries == nil {
				entries = []models.ProgressEntry{}
			}
			return clampPercent(payload.Percent), entries
		}
	}

	if strings.HasPrefix(trimmed, "[") {
		var entries []models.ProgressEntry
		if err := json.Unmarshal([]byte(trimmed), &entries); err == nil {
			if entries == nil {
				entries = []models.ProgressEntry{}
			}
			percent := 0
			for i := len(entries) - 1; i >= 0; i-- {
				if entries[i].Percent != nil {
					percent = clampPercent(*entries[i].Percent)
					break
				}
			}
			return percent, entries
		}
	}

	progressInt, _ := strconv.Atoi(trimmed)
	return clampPercent(progressInt), []models.ProgressEntry{}
}

func encodeStoredProgress(percent int, entries []models.ProgressEntry) string {
	if entries == nil {
		entries = []models.ProgressEntry{}
	}
	payload := storedProgressPayload{
		Percent: clampPercent(percent),
		Entries: entries,
	}
	encoded, err := json.Marshal(payload)
	if err != nil {
		return fmt.Sprintf("%d", clampPercent(percent))
	}
	return string(encoded)
}

func mapAppwriteProject(id string, p models.AppwriteProject) models.Project {
	progressInt, entries := parseStoredProgress(p.Progress)

	status := p.Status
	if status == "ongoing" || status == "Ongoing" || status == "" {
		status = "Active"
	}

	docs := p.Docs
	if docs == nil {
		docs = []string{}
	}

	return models.Project{
		ID:              id,
		Title:           p.Name,
		Subtitle:        p.Description,
		Category:        p.CategoryID,
		Status:          status,
		Progress:        progressInt,
		ProgressEntries: entries,
		StartDate:       p.StartDate,
		TargetDate:      p.TargetDate,
		CompletedDate:   p.CompletedDate,
		Thumbnail:       p.Thumbnail,
		Docs:            docs,
	}
}

func (s *ProjectsService) ListProjects() ([]models.Project, error) {
	response, err := s.Databases.ListDocuments(
		s.Config.DatabaseID,
		s.Config.ColProjects,
	)
	if err != nil {
		return nil, err
	}

	var customList struct {
		Documents []models.AppwriteProject `json:"documents"`
	}
	if err := response.Decode(&customList); err != nil {
		return nil, fmt.Errorf("failed to decode list: %w", err)
	}

	projects := make([]models.Project, 0, len(customList.Documents))
	for i, appProject := range customList.Documents {
		if i < len(response.Documents) && !DocBelongsToUser(response.Documents[i].Permissions, s.Scope) {
			continue
		}
		projects = append(projects, mapAppwriteProject(response.Documents[i].Id, appProject))
	}

	return projects, nil
}

func (s *ProjectsService) CreateProject(req models.Project) (*models.Project, error) {
	status := req.Status
	if status == "" {
		status = "Active"
	}

	progress := clampPercent(req.Progress)
	encodedProgress := encodeStoredProgress(progress, req.ProgressEntries)

	appwriteReq := map[string]interface{}{
		"name":        req.Title,
		"description": req.Subtitle,
		"categoryId":  req.Category,
		"status":      status,
		"progress":    encodedProgress,
	}

	if req.StartDate != "" {
		appwriteReq["startDate"] = formatToAppwriteDate(req.StartDate)
	}
	if req.TargetDate != "" {
		appwriteReq["targetDate"] = formatToAppwriteDate(req.TargetDate)
	}
	if req.CompletedDate != "" {
		appwriteReq["completedDate"] = formatToAppwriteDate(req.CompletedDate)
	} else if strings.EqualFold(status, "Completed") {
		appwriteReq["completedDate"] = time.Now().UTC().Format(time.RFC3339)
	}
	if isValidHttpURL(req.Thumbnail) {
		appwriteReq["thumbnail"] = strings.TrimSpace(req.Thumbnail)
	}
	if len(req.Docs) > 0 {
		validDocs := filterValidHttpURLs(req.Docs)
		if len(validDocs) > 0 {
			appwriteReq["docs"] = validDocs
		}
	}

	doc, err := s.Databases.CreateDocument(
		s.Config.DatabaseID,
		s.Config.ColProjects,
		"unique()",
		appwriteReq,
		CreateDocOptions(s.Databases, s.Scope.UserID)...,
	)
	if err != nil {
		return nil, err
	}

	var newAppProject models.AppwriteProject
	if err := doc.Decode(&newAppProject); err != nil {
		return nil, err
	}

	created := mapAppwriteProject(doc.Id, newAppProject)
	return &created, nil
}

func (s *ProjectsService) GetProject(id string) (*models.Project, error) {
	doc, err := s.Databases.GetDocument(
		s.Config.DatabaseID,
		s.Config.ColProjects,
		id,
	)
	if err != nil {
		return nil, err
	}

	var p models.AppwriteProject
	if err := doc.Decode(&p); err != nil {
		return nil, err
	}

	project := mapAppwriteProject(doc.Id, p)
	return &project, nil
}

func (s *ProjectsService) UpdateProject(id string, req map[string]interface{}) (*models.Project, error) {
	updateData := make(map[string]interface{})

	if v, ok := req["title"]; ok {
		updateData["name"] = v
	} else if v, ok := req["name"]; ok {
		updateData["name"] = v
	}

	if v, ok := req["subtitle"]; ok {
		updateData["description"] = v
	} else if v, ok := req["description"]; ok {
		updateData["description"] = v
	}

	if v, ok := req["category"]; ok {
		updateData["categoryId"] = v
	} else if v, ok := req["categoryId"]; ok {
		updateData["categoryId"] = v
	}

	if v, ok := req["status"].(string); ok && v != "" {
		updateData["status"] = v
		if strings.EqualFold(v, "Completed") {
			if _, hasCompleted := req["completedDate"]; !hasCompleted {
				updateData["completedDate"] = time.Now().UTC().Format(time.RFC3339)
			}
		}
	}

	// Handle progress & progressEntries while preserving existing logs when only percent changes
	_, hasProgress := req["progress"]
	_, hasEntries := req["progressEntries"]
	if hasProgress || hasEntries {
		currentPercent := 0
		currentEntries := []models.ProgressEntry{}

		if existing, err := s.GetProject(id); err == nil {
			currentPercent = existing.Progress
			if existing.ProgressEntries != nil {
				currentEntries = existing.ProgressEntries
			}
		}

		if hasProgress {
			switch val := req["progress"].(type) {
			case float64:
				currentPercent = clampPercent(int(val))
			case int:
				currentPercent = clampPercent(val)
			case string:
				p, parsedEntries := parseStoredProgress(val)
				currentPercent = p
				if !hasEntries && len(parsedEntries) > 0 {
					currentEntries = parsedEntries
				}
			}
		}

		if hasEntries {
			if rawBytes, err := json.Marshal(req["progressEntries"]); err == nil {
				var parsed []models.ProgressEntry
				if err := json.Unmarshal(rawBytes, &parsed); err == nil {
					currentEntries = parsed
				}
			}
		}

		updateData["progress"] = encodeStoredProgress(currentPercent, currentEntries)
	}

	if v, ok := req["startDate"].(string); ok {
		if v == "" {
			updateData["startDate"] = nil
		} else {
			updateData["startDate"] = formatToAppwriteDate(v)
		}
	}
	if v, ok := req["targetDate"].(string); ok {
		if v == "" {
			updateData["targetDate"] = nil
		} else {
			updateData["targetDate"] = formatToAppwriteDate(v)
		}
	}
	if v, ok := req["completedDate"].(string); ok {
		if v == "" {
			updateData["completedDate"] = nil
		} else {
			updateData["completedDate"] = formatToAppwriteDate(v)
		}
	}
	if v, ok := req["thumbnail"].(string); ok {
		if v == "" {
			updateData["thumbnail"] = nil
		} else if isValidHttpURL(v) {
			updateData["thumbnail"] = strings.TrimSpace(v)
		}
	}
	if rawDocs, ok := req["docs"]; ok {
		if rawBytes, err := json.Marshal(rawDocs); err == nil {
			var parsedDocs []string
			if err := json.Unmarshal(rawBytes, &parsedDocs); err == nil {
				updateData["docs"] = filterValidHttpURLs(parsedDocs)
			}
		}
	}

	doc, err := s.Databases.UpdateDocument(
		s.Config.DatabaseID,
		s.Config.ColProjects,
		id,
		s.Databases.WithUpdateDocumentData(updateData),
	)
	if err != nil {
		return nil, err
	}

	var p models.AppwriteProject
	if err := doc.Decode(&p); err != nil {
		return nil, err
	}

	project := mapAppwriteProject(doc.Id, p)
	return &project, nil
}

func (s *ProjectsService) AddProgressEntry(id string, entry models.ProgressEntry) (*models.Project, error) {
	existing, err := s.GetProject(id)
	if err != nil {
		return nil, err
	}

	if entry.ID == "" {
		entry.ID = fmt.Sprintf("%d", time.Now().UnixNano())
	}
	if entry.Date == "" {
		entry.Date = time.Now().Format("2006-01-02")
	}
	if entry.Time == "" {
		entry.Time = time.Now().Format("15:04")
	}

	entry.Attachments = filterValidHttpURLs(entry.Attachments)
	if strings.TrimSpace(entry.Note) == "" && len(entry.Attachments) > 0 {
		if len(entry.Attachments) == 1 {
			entry.Note = "Attached 1 file"
		} else {
			entry.Note = fmt.Sprintf("Attached %d files", len(entry.Attachments))
		}
	}

	nextPercent := existing.Progress
	if entry.Percent != nil {
		clamped := clampPercent(*entry.Percent)
		entry.Percent = &clamped
		nextPercent = clamped
	}

	entries := append([]models.ProgressEntry{entry}, existing.ProgressEntries...)
	encoded := encodeStoredProgress(nextPercent, entries)

	updateData := map[string]interface{}{
		"progress": encoded,
	}

	if len(entry.Attachments) > 0 {
		seen := make(map[string]bool, len(existing.Docs)+len(entry.Attachments))
		mergedDocs := make([]string, 0, len(existing.Docs)+len(entry.Attachments))
		for _, d := range existing.Docs {
			if !seen[d] {
				seen[d] = true
				mergedDocs = append(mergedDocs, d)
			}
		}
		for _, att := range entry.Attachments {
			if !seen[att] {
				seen[att] = true
				mergedDocs = append(mergedDocs, att)
			}
		}
		updateData["docs"] = mergedDocs
	}

	doc, err := s.Databases.UpdateDocument(
		s.Config.DatabaseID,
		s.Config.ColProjects,
		id,
		s.Databases.WithUpdateDocumentData(updateData),
	)
	if err != nil {
		return nil, err
	}

	var p models.AppwriteProject
	if err := doc.Decode(&p); err != nil {
		return nil, err
	}

	project := mapAppwriteProject(doc.Id, p)
	return &project, nil
}

func CollectOrphanedEntryDocs(existing *models.Project, entryID string) []string {
	if existing == nil {
		return nil
	}
	var removedAttachments []string
	stillUsed := make(map[string]bool)
	for _, item := range existing.ProgressEntries {
		if item.ID == entryID {
			removedAttachments = append(removedAttachments, item.Attachments...)
		} else {
			for _, att := range item.Attachments {
				stillUsed[att] = true
			}
		}
	}
	var orphaned []string
	for _, att := range removedAttachments {
		if !stillUsed[att] {
			orphaned = append(orphaned, att)
		}
	}
	return orphaned
}

func (s *ProjectsService) DeleteProgressEntry(id, entryID string) (*models.Project, error) {
	existing, err := s.GetProject(id)
	if err != nil {
		return nil, err
	}

	orphaned := CollectOrphanedEntryDocs(existing, entryID)
	orphanedSet := make(map[string]bool, len(orphaned))
	for _, u := range orphaned {
		orphanedSet[u] = true
	}

	filtered := make([]models.ProgressEntry, 0, len(existing.ProgressEntries))
	for _, item := range existing.ProgressEntries {
		if item.ID != entryID {
			filtered = append(filtered, item)
		}
	}

	encoded := encodeStoredProgress(existing.Progress, filtered)
	updateData := map[string]interface{}{
		"progress": encoded,
	}

	if len(orphanedSet) > 0 {
		remainingDocs := make([]string, 0, len(existing.Docs))
		for _, d := range existing.Docs {
			if !orphanedSet[d] {
				remainingDocs = append(remainingDocs, d)
			}
		}
		updateData["docs"] = remainingDocs
	}

	doc, err := s.Databases.UpdateDocument(
		s.Config.DatabaseID,
		s.Config.ColProjects,
		id,
		s.Databases.WithUpdateDocumentData(updateData),
	)
	if err != nil {
		return nil, err
	}

	var p models.AppwriteProject
	if err := doc.Decode(&p); err != nil {
		return nil, err
	}

	project := mapAppwriteProject(doc.Id, p)
	return &project, nil
}

func (s *ProjectsService) AddDoc(id, docURL string) (*models.Project, error) {
	if !isValidHttpURL(docURL) {
		return nil, fmt.Errorf("invalid document URL")
	}

	existing, err := s.GetProject(id)
	if err != nil {
		return nil, err
	}

	cleanURL := strings.TrimSpace(docURL)
	docs := make([]string, 0, len(existing.Docs)+1)
	for _, d := range existing.Docs {
		if d != cleanURL {
			docs = append(docs, d)
		}
	}
	docs = append(docs, cleanURL)

	doc, err := s.Databases.UpdateDocument(
		s.Config.DatabaseID,
		s.Config.ColProjects,
		id,
		s.Databases.WithUpdateDocumentData(map[string]interface{}{
			"docs": docs,
		}),
	)
	if err != nil {
		return nil, err
	}

	var p models.AppwriteProject
	if err := doc.Decode(&p); err != nil {
		return nil, err
	}

	project := mapAppwriteProject(doc.Id, p)
	return &project, nil
}

func (s *ProjectsService) RemoveDoc(id, docURL string) (*models.Project, error) {
	existing, err := s.GetProject(id)
	if err != nil {
		return nil, err
	}

	cleanURL := strings.TrimSpace(docURL)
	filtered := make([]string, 0, len(existing.Docs))
	for _, d := range existing.Docs {
		if d != cleanURL {
			filtered = append(filtered, d)
		}
	}

	updateData := map[string]interface{}{
		"docs": filtered,
	}

	// Also detach the deleted file URL from any progress entries referencing it
	entriesChanged := false
	updatedEntries := make([]models.ProgressEntry, len(existing.ProgressEntries))
	for i, entry := range existing.ProgressEntries {
		updatedEntries[i] = entry
		if len(entry.Attachments) > 0 {
			nextAtts := make([]string, 0, len(entry.Attachments))
			for _, att := range entry.Attachments {
				if att != cleanURL {
					nextAtts = append(nextAtts, att)
				} else {
					entriesChanged = true
				}
			}
			updatedEntries[i].Attachments = nextAtts
		}
	}
	if entriesChanged {
		updateData["progress"] = encodeStoredProgress(existing.Progress, updatedEntries)
	}

	doc, err := s.Databases.UpdateDocument(
		s.Config.DatabaseID,
		s.Config.ColProjects,
		id,
		s.Databases.WithUpdateDocumentData(updateData),
	)
	if err != nil {
		return nil, err
	}

	var p models.AppwriteProject
	if err := doc.Decode(&p); err != nil {
		return nil, err
	}

	project := mapAppwriteProject(doc.Id, p)
	return &project, nil
}

func (s *ProjectsService) DeleteProject(id string) error {
	_, err := s.Databases.DeleteDocument(
		s.Config.DatabaseID,
		s.Config.ColProjects,
		id,
	)
	return err
}

func formatToAppwriteDate(dateStr string) string {
	trimmed := strings.TrimSpace(dateStr)
	if len(trimmed) == 10 {
		return trimmed + "T00:00:00.000Z"
	}
	return trimmed
}

func isValidHttpURL(raw string) bool {
	trimmed := strings.TrimSpace(raw)
	return strings.HasPrefix(trimmed, "http://") || strings.HasPrefix(trimmed, "https://")
}

func filterValidHttpURLs(urls []string) []string {
	res := make([]string, 0, len(urls))
	for _, u := range urls {
		if isValidHttpURL(u) {
			res = append(res, strings.TrimSpace(u))
		}
	}
	return res
}
