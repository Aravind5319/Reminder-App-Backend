package services

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"openruntimes/handler/internal/config"
	"openruntimes/handler/internal/models"

	"github.com/appwrite/sdk-for-go/databases"
	appwriteModels "github.com/appwrite/sdk-for-go/models"
)

type RecordsService struct {
	Config    *config.Config
	Databases *databases.Databases
	Scope     UserScope
}

func NewRecordsService(cfg *config.Config, db *databases.Databases) *RecordsService {
	return &RecordsService{
		Config:    cfg,
		Databases: db,
	}
}

func parseStoredRecordContent(raw string) models.RecordContent {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return models.RecordContent{Entries: []models.RecordEntry{}}
	}

	if strings.HasPrefix(trimmed, "{") {
		var parsed models.RecordContent
		if err := json.Unmarshal([]byte(trimmed), &parsed); err == nil {
			if parsed.Entries == nil {
				parsed.Entries = []models.RecordEntry{}
			}
			return parsed
		}
	}

	if strings.HasPrefix(trimmed, "[") {
		var entries []models.RecordEntry
		if err := json.Unmarshal([]byte(trimmed), &entries); err == nil {
			if entries == nil {
				entries = []models.RecordEntry{}
			}
			return models.RecordContent{Entries: entries}
		}
	}

	return models.RecordContent{
		Entries: []models.RecordEntry{
			{
				ID:   "legacy-0",
				Note: trimmed,
			},
		},
	}
}

func encodeStoredRecordContent(c models.RecordContent) string {
	if c.Entries == nil {
		c.Entries = []models.RecordEntry{}
	}
	encoded, err := json.Marshal(c)
	if err != nil {
		return `{"entries":[]}`
	}
	return string(encoded)
}

func mergeRecordDocs(base []string, entries []models.RecordEntry) []string {
	seen := make(map[string]bool, len(base))
	out := make([]string, 0, len(base))
	for _, u := range filterValidHttpURLs(base) {
		if !seen[u] {
			seen[u] = true
			out = append(out, u)
		}
	}
	for _, entry := range entries {
		for _, u := range filterValidHttpURLs(entry.Attachments) {
			if !seen[u] {
				seen[u] = true
				out = append(out, u)
			}
		}
	}
	return out
}

func mapAppwriteRecord(id string, r models.AppwriteRecord) models.RecordItem {
	content := parseStoredRecordContent(r.Content)
	docs := mergeRecordDocs(append(append([]string{}, r.Docs...), content.Docs...), content.Entries)

	return models.RecordItem{
		ID:              id,
		Title:           r.Title,
		Subtitle:        r.Description,
		Description:     r.Description,
		Category:        r.CategoryID,
		CategoryID:      r.CategoryID,
		Type:            r.Type,
		Thumbnail:       r.Thumbnail,
		Date:            r.Date,
		Status:          r.Status,
		Content:         r.Content,
		Entries:         content.Entries,
		Reflection:      content.Reflection,
		SourceProjectID: content.SourceProjectID,
		StartDate:       content.StartDate,
		TargetDate:      content.TargetDate,
		CompletedDate:   content.CompletedDate,
		Docs:            docs,
	}
}

func isUnknownAttrError(err error, attr string) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "unknown attribute") && strings.Contains(msg, strings.ToLower(attr))
}

func (s *RecordsService) createDocWithDocsFallback(data map[string]interface{}) (*appwriteModels.Document, error) {
	opts := CreateDocOptions(s.Databases, s.Scope.UserID)
	doc, err := s.Databases.CreateDocument(
		s.Config.DatabaseID,
		s.Config.ColRecords,
		"unique()",
		data,
		opts...,
	)
	if err != nil && isUnknownAttrError(err, "docs") {
		delete(data, "docs")
		return s.Databases.CreateDocument(
			s.Config.DatabaseID,
			s.Config.ColRecords,
			"unique()",
			data,
			opts...,
		)
	}
	return doc, err
}

func (s *RecordsService) updateDocWithDocsFallback(id string, updateData map[string]interface{}) (*appwriteModels.Document, error) {
	doc, err := s.Databases.UpdateDocument(
		s.Config.DatabaseID,
		s.Config.ColRecords,
		id,
		s.Databases.WithUpdateDocumentData(updateData),
	)
	if err != nil && isUnknownAttrError(err, "docs") {
		delete(updateData, "docs")
		if len(updateData) == 0 {
			return s.Databases.GetDocument(s.Config.DatabaseID, s.Config.ColRecords, id)
		}
		return s.Databases.UpdateDocument(
			s.Config.DatabaseID,
			s.Config.ColRecords,
			id,
			s.Databases.WithUpdateDocumentData(updateData),
		)
	}
	return doc, err
}

func (s *RecordsService) ListRecords() ([]models.RecordItem, error) {
	response, err := s.Databases.ListDocuments(
		s.Config.DatabaseID,
		s.Config.ColRecords,
	)
	if err != nil {
		return nil, err
	}

	var customList struct {
		Documents []models.AppwriteRecord `json:"documents"`
	}
	if err := response.Decode(&customList); err != nil {
		return nil, fmt.Errorf("failed to decode records list: %w", err)
	}

	results := make([]models.RecordItem, 0, len(customList.Documents))
	for i, doc := range customList.Documents {
		if i < len(response.Documents) && !DocBelongsToUser(response.Documents[i].Permissions, s.Scope) {
			continue
		}
		docID := doc.ID
		if i < len(response.Documents) && response.Documents[i].Id != "" {
			docID = response.Documents[i].Id
		}
		results = append(results, mapAppwriteRecord(docID, doc))
	}

	return results, nil
}

func (s *RecordsService) GetRecord(id string) (*models.RecordItem, error) {
	doc, err := s.Databases.GetDocument(
		s.Config.DatabaseID,
		s.Config.ColRecords,
		id,
	)
	if err != nil {
		return nil, err
	}

	var raw models.AppwriteRecord
	if err := doc.Decode(&raw); err != nil {
		return nil, fmt.Errorf("failed to decode record: %w", err)
	}

	item := mapAppwriteRecord(doc.Id, raw)
	return &item, nil
}

func sanitizeRecordEntries(entries []models.RecordEntry) []models.RecordEntry {
	out := make([]models.RecordEntry, 0, len(entries))
	baseNano := time.Now().UnixNano()
	for i, e := range entries {
		e.Attachments = filterValidHttpURLs(e.Attachments)
		e.Note = strings.TrimSpace(e.Note)
		e.Date = strings.TrimSpace(e.Date)
		e.Time = strings.TrimSpace(e.Time)
		if e.Note == "" && len(e.Attachments) == 0 {
			continue
		}
		if e.Note == "" && len(e.Attachments) > 0 {
			if len(e.Attachments) == 1 {
				e.Note = "Attached 1 file"
			} else {
				e.Note = fmt.Sprintf("Attached %d files", len(e.Attachments))
			}
		}
		if e.ID == "" {
			e.ID = fmt.Sprintf("%d-%d", baseNano, i)
		}
		if len(e.Reactions) > 0 {
			seenReact := make(map[string]bool, len(e.Reactions))
			cleanReact := make([]string, 0, len(e.Reactions))
			for _, r := range e.Reactions {
				tr := strings.TrimSpace(r)
				if tr != "" && !seenReact[tr] {
					seenReact[tr] = true
					cleanReact = append(cleanReact, tr)
				}
			}
			e.Reactions = cleanReact
		}
		out = append(out, e)
	}
	return out
}

func (s *RecordsService) CreateRecord(req models.RecordItem) (*models.RecordItem, error) {
	description := strings.TrimSpace(req.Description)
	if description == "" {
		description = strings.TrimSpace(req.Subtitle)
	}

	categoryID := strings.TrimSpace(req.CategoryID)
	if categoryID == "" {
		categoryID = strings.TrimSpace(req.Category)
	}

	dateStr := strings.TrimSpace(req.Date)
	if dateStr == "" {
		dateStr = time.Now().UTC().Format(time.RFC3339)
	} else {
		dateStr = formatToAppwriteDate(dateStr)
	}

	content := parseStoredRecordContent(req.Content)
	if len(req.Entries) > 0 {
		content.Entries = sanitizeRecordEntries(req.Entries)
	} else {
		content.Entries = sanitizeRecordEntries(content.Entries)
	}
	if req.Reflection != nil {
		content.Reflection = req.Reflection
	}
	if req.SourceProjectID != "" {
		content.SourceProjectID = req.SourceProjectID
	}
	if req.StartDate != "" {
		content.StartDate = req.StartDate
	}
	if req.TargetDate != "" {
		content.TargetDate = req.TargetDate
	}
	if req.CompletedDate != "" {
		content.CompletedDate = req.CompletedDate
	}

	docs := mergeRecordDocs(req.Docs, content.Entries)
	if len(docs) > 0 {
		content.Docs = docs
	}

	data := map[string]interface{}{
		"title":   strings.TrimSpace(req.Title),
		"date":    dateStr,
		"content": encodeStoredRecordContent(content),
	}

	if description != "" {
		data["description"] = description
	}
	if categoryID != "" {
		data["categoryId"] = categoryID
	}
	if strings.TrimSpace(req.Type) != "" {
		data["type"] = strings.TrimSpace(req.Type)
	}
	if strings.TrimSpace(req.Status) != "" {
		data["status"] = strings.TrimSpace(req.Status)
	}
	if isValidHttpURL(req.Thumbnail) {
		data["thumbnail"] = strings.TrimSpace(req.Thumbnail)
	}
	if len(docs) > 0 {
		data["docs"] = docs
	}

	doc, err := s.createDocWithDocsFallback(data)
	if err != nil {
		return nil, err
	}

	var created models.AppwriteRecord
	if err := doc.Decode(&created); err != nil {
		return nil, fmt.Errorf("failed to decode newly created record: %w", err)
	}

	mapped := mapAppwriteRecord(doc.Id, created)
	return &mapped, nil
}

func (s *RecordsService) UpdateRecord(id string, req map[string]interface{}) (*models.RecordItem, error) {
	updateData := map[string]interface{}{}

	if title, ok := req["title"].(string); ok {
		updateData["title"] = strings.TrimSpace(title)
	}
	if desc, ok := req["description"].(string); ok {
		updateData["description"] = strings.TrimSpace(desc)
	} else if sub, ok := req["subtitle"].(string); ok {
		updateData["description"] = strings.TrimSpace(sub)
	}

	if catID, ok := req["categoryId"].(string); ok && strings.TrimSpace(catID) != "" {
		updateData["categoryId"] = strings.TrimSpace(catID)
	} else if cat, ok := req["category"].(string); ok && strings.TrimSpace(cat) != "" {
		updateData["categoryId"] = strings.TrimSpace(cat)
	}

	if dateVal, ok := req["date"].(string); ok && strings.TrimSpace(dateVal) != "" {
		updateData["date"] = formatToAppwriteDate(dateVal)
	}

	if thumb, ok := req["thumbnail"].(string); ok {
		trimmed := strings.TrimSpace(thumb)
		if trimmed == "" {
			updateData["thumbnail"] = nil
		} else if isValidHttpURL(trimmed) {
			updateData["thumbnail"] = trimmed
		}
	}

	if statusVal, ok := req["status"].(string); ok {
		updateData["status"] = strings.TrimSpace(statusVal)
	}
	if typeVal, ok := req["type"].(string); ok {
		updateData["type"] = strings.TrimSpace(typeVal)
	}

	_, hasContent := req["content"]
	_, hasEntries := req["entries"]
	_, hasReflection := req["reflection"]
	_, hasDocs := req["docs"]
	startDateVal, hasStartDate := req["startDate"].(string)
	completedDateVal, hasCompletedDate := req["completedDate"].(string)

	var existing *models.RecordItem
	if hasContent || hasEntries || hasReflection || hasDocs || hasStartDate || hasCompletedDate {
		var err error
		existing, err = s.GetRecord(id)
		if err != nil {
			return nil, err
		}
	}

	if hasContent || hasEntries || hasReflection || hasStartDate || hasCompletedDate {
		content := models.RecordContent{
			SourceProjectID: existing.SourceProjectID,
			StartDate:       existing.StartDate,
			TargetDate:      existing.TargetDate,
			CompletedDate:   existing.CompletedDate,
			Entries:         existing.Entries,
			Reflection:      existing.Reflection,
		}
		if hasContent {
			if rawContent, ok := req["content"].(string); ok {
				parsed := parseStoredRecordContent(rawContent)
				content = parsed
			}
		}
		if hasStartDate {
			content.StartDate = strings.TrimSpace(startDateVal)
		}
		if hasCompletedDate {
			content.CompletedDate = strings.TrimSpace(completedDateVal)
		}
		if hasEntries {
			if rawBytes, err := json.Marshal(req["entries"]); err == nil {
				var parsed []models.RecordEntry
				if err := json.Unmarshal(rawBytes, &parsed); err == nil {
					content.Entries = sanitizeRecordEntries(parsed)
				}
			}
		}
		if hasReflection {
			if rawBytes, err := json.Marshal(req["reflection"]); err == nil {
				var refl models.RecordReflection
				if err := json.Unmarshal(rawBytes, &refl); err == nil {
					content.Reflection = &refl
				}
			}
		}
		merged := mergeRecordDocs(existing.Docs, content.Entries)
		if len(merged) > 0 {
			content.Docs = merged
		} else {
			content.Docs = nil
		}
		updateData["content"] = encodeStoredRecordContent(content)
		if !hasDocs && (len(merged) > 0 || len(existing.Docs) > 0) {
			updateData["docs"] = merged
		}
	}

	if hasDocs {
		if rawBytes, err := json.Marshal(req["docs"]); err == nil {
			var parsedDocs []string
			if err := json.Unmarshal(rawBytes, &parsedDocs); err == nil {
				valid := filterValidHttpURLs(parsedDocs)
				if len(valid) > 0 || (existing != nil && len(existing.Docs) > 0) {
					updateData["docs"] = valid
				}
			}
		}
	}

	doc, err := s.updateDocWithDocsFallback(id, updateData)
	if err != nil {
		return nil, err
	}

	var updated models.AppwriteRecord
	if err := doc.Decode(&updated); err != nil {
		return nil, fmt.Errorf("failed to decode updated record: %w", err)
	}

	mapped := mapAppwriteRecord(doc.Id, updated)
	return &mapped, nil
}

func (s *RecordsService) AddRecordEntry(id string, entry models.RecordEntry) (*models.RecordItem, error) {
	existing, err := s.GetRecord(id)
	if err != nil {
		return nil, err
	}

	cleaned := sanitizeRecordEntries([]models.RecordEntry{entry})
	if len(cleaned) == 0 {
		return nil, fmt.Errorf("entry note or attachments are required")
	}
	newEntry := cleaned[0]

	entries := append([]models.RecordEntry{newEntry}, existing.Entries...)
	merged := mergeRecordDocs(existing.Docs, entries)
	content := models.RecordContent{
		SourceProjectID: existing.SourceProjectID,
		StartDate:       existing.StartDate,
		TargetDate:      existing.TargetDate,
		CompletedDate:   existing.CompletedDate,
		Entries:         entries,
		Reflection:      existing.Reflection,
		Docs:            merged,
	}

	updateData := map[string]interface{}{
		"content": encodeStoredRecordContent(content),
	}

	if len(newEntry.Attachments) > 0 {
		updateData["docs"] = merged
	}

	doc, err := s.updateDocWithDocsFallback(id, updateData)
	if err != nil {
		return nil, err
	}

	var updated models.AppwriteRecord
	if err := doc.Decode(&updated); err != nil {
		return nil, fmt.Errorf("failed to decode updated record: %w", err)
	}

	mapped := mapAppwriteRecord(doc.Id, updated)
	return &mapped, nil
}

func CollectOrphanedRecordDocs(existing *models.RecordItem, entryID string) []string {
	if existing == nil {
		return nil
	}
	var removed []string
	stillUsed := make(map[string]bool)
	for _, item := range existing.Entries {
		if item.ID == entryID {
			removed = append(removed, item.Attachments...)
		} else {
			for _, att := range item.Attachments {
				stillUsed[att] = true
			}
		}
	}
	var orphaned []string
	for _, u := range removed {
		if !stillUsed[u] {
			orphaned = append(orphaned, u)
		}
	}
	return orphaned
}

func (s *RecordsService) DeleteRecordEntry(id, entryID string) (*models.RecordItem, error) {
	existing, err := s.GetRecord(id)
	if err != nil {
		return nil, err
	}

	orphaned := CollectOrphanedRecordDocs(existing, entryID)
	orphanedSet := make(map[string]bool, len(orphaned))
	for _, u := range orphaned {
		orphanedSet[u] = true
	}

	filtered := make([]models.RecordEntry, 0, len(existing.Entries))
	for _, item := range existing.Entries {
		if item.ID != entryID {
			filtered = append(filtered, item)
		}
	}

	remainingDocs := make([]string, 0, len(existing.Docs))
	for _, d := range existing.Docs {
		if !orphanedSet[d] {
			remainingDocs = append(remainingDocs, d)
		}
	}

	content := models.RecordContent{
		SourceProjectID: existing.SourceProjectID,
		StartDate:       existing.StartDate,
		TargetDate:      existing.TargetDate,
		CompletedDate:   existing.CompletedDate,
		Entries:         filtered,
		Reflection:      existing.Reflection,
		Docs:            remainingDocs,
	}

	updateData := map[string]interface{}{
		"content": encodeStoredRecordContent(content),
	}

	if len(orphanedSet) > 0 {
		updateData["docs"] = remainingDocs
	}

	doc, err := s.updateDocWithDocsFallback(id, updateData)
	if err != nil {
		return nil, err
	}

	var updated models.AppwriteRecord
	if err := doc.Decode(&updated); err != nil {
		return nil, fmt.Errorf("failed to decode updated record: %w", err)
	}

	mapped := mapAppwriteRecord(doc.Id, updated)
	return &mapped, nil
}

func (s *RecordsService) AddDoc(id, docURL string) (*models.RecordItem, error) {
	if !isValidHttpURL(docURL) {
		return nil, fmt.Errorf("invalid document URL")
	}

	existing, err := s.GetRecord(id)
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

	content := models.RecordContent{
		SourceProjectID: existing.SourceProjectID,
		StartDate:       existing.StartDate,
		TargetDate:      existing.TargetDate,
		CompletedDate:   existing.CompletedDate,
		Entries:         existing.Entries,
		Reflection:      existing.Reflection,
		Docs:            docs,
	}

	doc, err := s.updateDocWithDocsFallback(id, map[string]interface{}{
		"docs":    docs,
		"content": encodeStoredRecordContent(content),
	})
	if err != nil {
		return nil, err
	}

	var updated models.AppwriteRecord
	if err := doc.Decode(&updated); err != nil {
		return nil, fmt.Errorf("failed to decode updated record: %w", err)
	}

	mapped := mapAppwriteRecord(doc.Id, updated)
	return &mapped, nil
}

func (s *RecordsService) RemoveDoc(id, docURL string) (*models.RecordItem, error) {
	existing, err := s.GetRecord(id)
	if err != nil {
		return nil, err
	}

	cleanURL := strings.TrimSpace(docURL)
	filteredDocs := make([]string, 0, len(existing.Docs))
	for _, d := range existing.Docs {
		if d != cleanURL {
			filteredDocs = append(filteredDocs, d)
		}
	}

	updateData := map[string]interface{}{
		"docs": filteredDocs,
	}

	updatedEntries := make([]models.RecordEntry, len(existing.Entries))
	for i, entry := range existing.Entries {
		updatedEntries[i] = entry
		if len(entry.Attachments) > 0 {
			nextAtts := make([]string, 0, len(entry.Attachments))
			for _, att := range entry.Attachments {
				if att != cleanURL {
					nextAtts = append(nextAtts, att)
				}
			}
			updatedEntries[i].Attachments = nextAtts
		}
	}
	content := models.RecordContent{
		SourceProjectID: existing.SourceProjectID,
		StartDate:       existing.StartDate,
		TargetDate:      existing.TargetDate,
		CompletedDate:   existing.CompletedDate,
		Entries:         updatedEntries,
		Reflection:      existing.Reflection,
		Docs:            filteredDocs,
	}
	updateData["content"] = encodeStoredRecordContent(content)

	doc, err := s.updateDocWithDocsFallback(id, updateData)
	if err != nil {
		return nil, err
	}

	var updated models.AppwriteRecord
	if err := doc.Decode(&updated); err != nil {
		return nil, fmt.Errorf("failed to decode updated record: %w", err)
	}

	mapped := mapAppwriteRecord(doc.Id, updated)
	return &mapped, nil
}

func (s *RecordsService) DeleteRecord(id string) error {
	_, err := s.Databases.DeleteDocument(
		s.Config.DatabaseID,
		s.Config.ColRecords,
		id,
	)
	return err
}

func splitInlineAttachmentsMarker(rawNote string) (string, []string) {
	const marker = "\n[attachments]\n"
	idx := strings.Index(rawNote, marker)
	if idx == -1 {
		return strings.TrimSpace(rawNote), nil
	}
	cleanNote := strings.TrimSpace(rawNote[:idx])
	rawLines := strings.Split(rawNote[idx+len(marker):], "\n")
	urls := filterValidHttpURLs(rawLines)
	return cleanNote, urls
}

func buildEntriesFromProject(project *models.Project) []models.RecordEntry {
	entries := make([]models.RecordEntry, 0, len(project.ProgressEntries)+2)
	for _, pe := range project.ProgressEntries {
		cleanNote, inlineAtts := splitInlineAttachmentsMarker(pe.Note)
		seen := make(map[string]bool)
		mergedAtts := make([]string, 0, len(pe.Attachments)+len(inlineAtts))
		for _, u := range filterValidHttpURLs(pe.Attachments) {
			if !seen[u] {
				seen[u] = true
				mergedAtts = append(mergedAtts, u)
			}
		}
		for _, u := range inlineAtts {
			if !seen[u] {
				seen[u] = true
				mergedAtts = append(mergedAtts, u)
			}
		}
		entries = append(entries, models.RecordEntry{
			ID:          pe.ID,
			Date:        pe.Date,
			Time:        pe.Time,
			Note:        cleanNote,
			Attachments: mergedAtts,
		})
	}

	// Preserve any legacy ---LOG--- lines in subtitle
	parts := strings.Split(project.Subtitle, "---LOG---")
	for i := 1; i < len(parts); i++ {
		logStr := strings.TrimSpace(parts[i])
		if logStr == "" {
			continue
		}
		splitIdx := strings.Index(logStr, "|")
		datePart := ""
		notePart := logStr
		if splitIdx != -1 {
			datePart = strings.TrimSpace(logStr[:splitIdx])
			notePart = strings.TrimSpace(logStr[splitIdx+1:])
		}
		entries = append(entries, models.RecordEntry{
			ID:   fmt.Sprintf("legacy-%d", i-1),
			Date: datePart,
			Note: notePart,
		})
	}

	return sanitizeRecordEntries(entries)
}

func (s *RecordsService) UpsertRecordFromProject(project *models.Project) (*models.RecordItem, error) {
	if project == nil {
		return nil, fmt.Errorf("project is nil")
	}

	description := strings.TrimSpace(strings.Split(project.Subtitle, "---LOG---")[0])
	entries := buildEntriesFromProject(project)
	docs := mergeRecordDocs(project.Docs, entries)
	completedDate := strings.TrimSpace(project.CompletedDate)
	recordDate := completedDate
	if recordDate == "" {
		recordDate = time.Now().UTC().Format(time.RFC3339)
		completedDate = recordDate
	}

	existingList, err := s.ListRecords()
	if err == nil {
		for _, rec := range existingList {
			if rec.SourceProjectID == project.ID {
				updatedContent := models.RecordContent{
					SourceProjectID: project.ID,
					StartDate:       project.StartDate,
					TargetDate:      project.TargetDate,
					CompletedDate:   completedDate,
					Entries:         entries,
					Reflection:      rec.Reflection,
					Docs:            docs,
				}
				return s.UpdateRecord(rec.ID, map[string]interface{}{
					"title":       project.Title,
					"description": description,
					"categoryId":  project.Category,
					"type":        "Project",
					"status":      "Completed",
					"thumbnail":   project.Thumbnail,
					"date":        recordDate,
					"content":     encodeStoredRecordContent(updatedContent),
					"docs":        docs,
				})
			}
		}
	}

	return s.CreateRecord(models.RecordItem{
		Title:           project.Title,
		Description:     description,
		CategoryID:      project.Category,
		Type:            "Project",
		Status:          "Completed",
		Thumbnail:       project.Thumbnail,
		Date:            recordDate,
		SourceProjectID: project.ID,
		StartDate:       project.StartDate,
		TargetDate:      project.TargetDate,
		CompletedDate:   completedDate,
		Entries:         entries,
		Docs:            docs,
	})
}

func (s *RecordsService) MoveRecordToProject(id string, projectsSvc *ProjectsService) (*models.Project, error) {
	rec, err := s.GetRecord(id)
	if err != nil {
		return nil, err
	}

	fallbackDate := strings.TrimSpace(rec.Date)
	if len(fallbackDate) > 10 {
		fallbackDate = fallbackDate[:10]
	}
	if fallbackDate == "" {
		fallbackDate = time.Now().Format("2006-01-02")
	}

	progressEntries := make([]models.ProgressEntry, 0, len(rec.Entries)+1)
	for _, entry := range rec.Entries {
		d := strings.TrimSpace(entry.Date)
		if d == "" {
			d = fallbackDate
		}
		t := strings.TrimSpace(entry.Time)
		if t == "" {
			t = "09:00"
		}
		note := strings.TrimSpace(entry.Note)
		if len(entry.Reactions) > 0 {
			note = fmt.Sprintf("%s [%s]", note, strings.Join(entry.Reactions, ", "))
		}
		progressEntries = append(progressEntries, models.ProgressEntry{
			ID:          entry.ID,
			Date:        d,
			Time:        t,
			Note:        note,
			Attachments: entry.Attachments,
		})
	}

	if rec.Reflection != nil {
		var reflParts []string
		if strings.TrimSpace(rec.Reflection.MistakesFaced) != "" {
			reflParts = append(reflParts, "Mistakes Faced: "+strings.TrimSpace(rec.Reflection.MistakesFaced))
		}
		if strings.TrimSpace(rec.Reflection.HowToLevelUp) != "" {
			reflParts = append(reflParts, "How to Level Up: "+strings.TrimSpace(rec.Reflection.HowToLevelUp))
		}
		if len(reflParts) > 0 {
			progressEntries = append(progressEntries, models.ProgressEntry{
				ID:   fmt.Sprintf("refl-%d", time.Now().UnixNano()),
				Date: fallbackDate,
				Time: "09:00",
				Note: strings.Join(reflParts, "\n"),
			})
		}
	}

	startDate := strings.TrimSpace(rec.StartDate)
	if startDate == "" {
		startDate = fallbackDate
	}

	description := strings.TrimSpace(rec.Description)
	if description == "" {
		description = strings.TrimSpace(rec.Subtitle)
	}

	category := strings.TrimSpace(rec.CategoryID)
	if category == "" {
		category = strings.TrimSpace(rec.Category)
	}

	createdProject, err := projectsSvc.CreateProject(models.Project{
		Title:           rec.Title,
		Subtitle:        description,
		Category:        category,
		Status:          "Active",
		Progress:        0,
		ProgressEntries: progressEntries,
		StartDate:       startDate,
		TargetDate:      strings.TrimSpace(rec.TargetDate),
		Thumbnail:       strings.TrimSpace(rec.Thumbnail),
		Docs:            mergeRecordDocs(rec.Docs, rec.Entries),
	})
	if err != nil {
		return nil, err
	}

	// Remove the record row now that all data, entries, and file URLs live back in Projects
	if delErr := s.DeleteRecord(id); delErr != nil {
		return nil, fmt.Errorf("project created (%s) but failed to remove record: %w", createdProject.ID, delErr)
	}

	return createdProject, nil
}
