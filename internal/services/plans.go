package services

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"openruntimes/handler/internal/config"
	"openruntimes/handler/internal/models"

	"github.com/appwrite/sdk-for-go/databases"
)

type PlansService struct {
	Config    *config.Config
	Databases *databases.Databases
	Scope     UserScope
}

func NewPlansService(cfg *config.Config, db *databases.Databases) *PlansService {
	return &PlansService{
		Config:    cfg,
		Databases: db,
	}
}

func (s *PlansService) collectionID() (string, error) {
	colID, err := resolveCollectionID(s.Config, s.Config.ColPlans, "plans")
	if err != nil {
		return "", err
	}
	s.Config.ColPlans = colID
	return colID, nil
}

func parsePlanStepsPayload(raw string) models.PlanStepsPayload {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return models.PlanStepsPayload{Steps: []models.PlanStep{}}
	}
	if strings.HasPrefix(trimmed, "{") {
		var payload models.PlanStepsPayload
		if err := json.Unmarshal([]byte(trimmed), &payload); err == nil {
			if payload.Steps == nil {
				payload.Steps = []models.PlanStep{}
			}
			return payload
		}
	}
	if strings.HasPrefix(trimmed, "[") {
		var steps []models.PlanStep
		if err := json.Unmarshal([]byte(trimmed), &steps); err == nil {
			if steps == nil {
				steps = []models.PlanStep{}
			}
			return models.PlanStepsPayload{Steps: steps}
		}
	}
	return models.PlanStepsPayload{Steps: []models.PlanStep{}}
}

func sanitizePlanSteps(steps []models.PlanStep) []models.PlanStep {
	out := make([]models.PlanStep, 0, len(steps))
	baseNano := time.Now().UnixNano()
	for i, step := range steps {
		step.Title = strings.TrimSpace(step.Title)
		step.Date = strings.TrimSpace(step.Date)
		step.Time = strings.TrimSpace(step.Time)
		step.Notes = strings.TrimSpace(step.Notes)
		if step.Title == "" {
			continue
		}
		if step.ID == "" {
			step.ID = fmt.Sprintf("step-%d-%d", baseNano, i)
		}
		out = append(out, step)
	}
	return out
}

func encodePlanStepsPayload(projectID string, steps []models.PlanStep) string {
	payload := models.PlanStepsPayload{
		ProjectID: strings.TrimSpace(projectID),
		Steps:     sanitizePlanSteps(steps),
	}
	encoded, err := json.Marshal(payload)
	if err != nil {
		return `{"steps":[]}`
	}
	return string(encoded)
}

func mapAppwritePlan(id string, p models.AppwritePlan) models.Plan {
	payload := parsePlanStepsPayload(p.Steps)
	status := strings.TrimSpace(p.Status)
	if status == "" {
		status = "Active"
	}
	priority := strings.TrimSpace(p.Priority)
	if priority == "" {
		priority = "Medium"
	}
	return models.Plan{
		ID:          id,
		Title:       p.Title,
		Description: p.Description,
		Category:    p.CategoryID,
		CategoryID:  p.CategoryID,
		ProjectID:   payload.ProjectID,
		TargetDate:  p.TargetDate,
		Priority:    priority,
		Status:      status,
		Steps:       payload.Steps,
	}
}

func (s *PlansService) ListPlans() ([]models.Plan, error) {
	colID, err := s.collectionID()
	if err != nil {
		return nil, err
	}

	resp, err := s.Databases.ListDocuments(
		s.Config.DatabaseID,
		colID,
	)
	if err != nil {
		return nil, err
	}

	var customList struct {
		Documents []models.AppwritePlan `json:"documents"`
	}
	if err := resp.Decode(&customList); err != nil {
		return nil, fmt.Errorf("failed to decode plans list: %w", err)
	}

	plans := make([]models.Plan, 0, len(customList.Documents))
	for i := len(customList.Documents) - 1; i >= 0; i-- {
		if i < len(resp.Documents) && !DocBelongsToUser(resp.Documents[i].Permissions, s.Scope) {
			continue
		}
		raw := customList.Documents[i]
		docID := raw.ID
		if i < len(resp.Documents) && resp.Documents[i].Id != "" {
			docID = resp.Documents[i].Id
		}
		mapped := mapAppwritePlan(docID, raw)
		if i < len(resp.Documents) {
			mapped.OwnerUserID, mapped.OwnerEmail = ExtractDocumentOwner(resp.Documents[i].Permissions)
		}
		plans = append(plans, mapped)
	}
	return plans, nil
}

func (s *PlansService) GetPlan(id string) (*models.Plan, error) {
	colID, err := s.collectionID()
	if err != nil {
		return nil, err
	}
	doc, err := s.Databases.GetDocument(s.Config.DatabaseID, colID, id)
	if err != nil {
		return nil, err
	}
	var raw models.AppwritePlan
	if err := doc.Decode(&raw); err != nil {
		return nil, fmt.Errorf("failed to decode plan: %w", err)
	}
	mapped := mapAppwritePlan(doc.Id, raw)
	mapped.OwnerUserID, mapped.OwnerEmail = ExtractDocumentOwner(doc.Permissions)
	return &mapped, nil
}

func (s *PlansService) CreatePlan(req models.Plan) (*models.Plan, error) {
	colID, err := s.collectionID()
	if err != nil {
		return nil, err
	}

	categoryID := strings.TrimSpace(req.CategoryID)
	if categoryID == "" {
		categoryID = strings.TrimSpace(req.Category)
	}
	priority := strings.TrimSpace(req.Priority)
	if priority == "" {
		priority = "Medium"
	}
	status := strings.TrimSpace(req.Status)
	if status == "" {
		status = "Active"
	}

	data := map[string]interface{}{
		"title":    strings.TrimSpace(req.Title),
		"priority": priority,
		"status":   status,
		"steps":    encodePlanStepsPayload(req.ProjectID, req.Steps),
	}

	if desc := strings.TrimSpace(req.Description); desc != "" {
		data["description"] = desc
	}
	if categoryID != "" {
		data["categoryId"] = categoryID
	}
	if td := strings.TrimSpace(req.TargetDate); td != "" {
		data["targetDate"] = formatToAppwriteDate(td)
	}

	doc, err := s.Databases.CreateDocument(s.Config.DatabaseID, colID, "unique()", data, CreateDocOptions(s.Databases, s.Scope.UserID)...)
	if err != nil {
		return nil, err
	}
	var raw models.AppwritePlan
	if err := doc.Decode(&raw); err != nil {
		return nil, fmt.Errorf("failed to decode newly created plan: %w", err)
	}
	mapped := mapAppwritePlan(doc.Id, raw)
	mapped.OwnerUserID, mapped.OwnerEmail = ExtractDocumentOwner(doc.Permissions)
	return &mapped, nil
}

func (s *PlansService) UpdatePlan(id string, req map[string]interface{}) (*models.Plan, error) {
	colID, err := s.collectionID()
	if err != nil {
		return nil, err
	}
	existing, err := s.GetPlan(id)
	if err != nil {
		return nil, err
	}

	updateData := map[string]interface{}{}
	if title, ok := req["title"].(string); ok {
		updateData["title"] = strings.TrimSpace(title)
	}
	if desc, ok := req["description"].(string); ok {
		updateData["description"] = strings.TrimSpace(desc)
	}
	if catID, ok := req["categoryId"].(string); ok {
		updateData["categoryId"] = strings.TrimSpace(catID)
	} else if cat, ok := req["category"].(string); ok {
		updateData["categoryId"] = strings.TrimSpace(cat)
	}
	if prio, ok := req["priority"].(string); ok && strings.TrimSpace(prio) != "" {
		updateData["priority"] = strings.TrimSpace(prio)
	}
	if status, ok := req["status"].(string); ok && strings.TrimSpace(status) != "" {
		updateData["status"] = strings.TrimSpace(status)
	}
	if td, ok := req["targetDate"].(string); ok {
		trimmedTD := strings.TrimSpace(td)
		if trimmedTD == "" {
			updateData["targetDate"] = nil
		} else {
			updateData["targetDate"] = formatToAppwriteDate(trimmedTD)
		}
	}

	nextProjectID := existing.ProjectID
	projectIDSet := false
	if pid, ok := req["projectId"].(string); ok {
		nextProjectID = strings.TrimSpace(pid)
		projectIDSet = true
	}

	nextSteps := existing.Steps
	stepsSet := false
	if rawSteps, ok := req["steps"]; ok {
		encoded, err := json.Marshal(rawSteps)
		if err == nil {
			var parsed []models.PlanStep
			if err := json.Unmarshal(encoded, &parsed); err == nil {
				nextSteps = parsed
				stepsSet = true
			}
		}
	}

	if projectIDSet || stepsSet {
		updateData["steps"] = encodePlanStepsPayload(nextProjectID, nextSteps)
	}

	if len(updateData) == 0 {
		return existing, nil
	}

	doc, err := s.Databases.UpdateDocument(
		s.Config.DatabaseID,
		colID,
		id,
		s.Databases.WithUpdateDocumentData(updateData),
	)
	if err != nil {
		return nil, err
	}
	var raw models.AppwritePlan
	if err := doc.Decode(&raw); err != nil {
		return nil, fmt.Errorf("failed to decode updated plan: %w", err)
	}
	mapped := mapAppwritePlan(doc.Id, raw)
	mapped.OwnerUserID, mapped.OwnerEmail = ExtractDocumentOwner(doc.Permissions)
	return &mapped, nil
}

func (s *PlansService) ToggleStep(planID, stepID string) (*models.Plan, error) {
	existing, err := s.GetPlan(planID)
	if err != nil {
		return nil, err
	}

	updated := false
	allDone := len(existing.Steps) > 0
	for i := range existing.Steps {
		if existing.Steps[i].ID == stepID {
			existing.Steps[i].Completed = !existing.Steps[i].Completed
			updated = true
		}
		if !existing.Steps[i].Completed {
			allDone = false
		}
	}
	if !updated {
		return existing, nil
	}

	nextStatus := existing.Status
	if allDone {
		nextStatus = "Completed"
	} else if strings.EqualFold(existing.Status, "Completed") {
		nextStatus = "Active"
	}

	return s.UpdatePlan(planID, map[string]interface{}{
		"steps":  existing.Steps,
		"status": nextStatus,
	})
}

func (s *PlansService) DeletePlan(id string) error {
	colID, err := s.collectionID()
	if err != nil {
		return err
	}
	_, err = s.Databases.DeleteDocument(s.Config.DatabaseID, colID, id)
	return err
}
