package services

import (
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
}

func NewProjectsService(cfg *config.Config, db *databases.Databases) *ProjectsService {
	return &ProjectsService{
		Config:    cfg,
		Databases: db,
	}
}

func mapAppwriteProject(id string, p models.AppwriteProject) models.Project {
	progressInt, _ := strconv.Atoi(strings.TrimSpace(p.Progress))
	if progressInt < 0 {
		progressInt = 0
	} else if progressInt > 100 {
		progressInt = 100
	}

	status := p.Status
	if status == "ongoing" || status == "Ongoing" || status == "" {
		status = "Active"
	}

	return models.Project{
		ID:            id,
		Title:         p.Name,
		Subtitle:      p.Description,
		Category:      p.CategoryID,
		Status:        status,
		Progress:      progressInt,
		StartDate:     p.StartDate,
		TargetDate:    p.TargetDate,
		CompletedDate: p.CompletedDate,
		Thumbnail:     p.Thumbnail,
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
		projects = append(projects, mapAppwriteProject(response.Documents[i].Id, appProject))
	}

	return projects, nil
}

func (s *ProjectsService) CreateProject(req models.Project) (*models.Project, error) {
	status := req.Status
	if status == "" {
		status = "Active"
	}

	progress := req.Progress
	if progress < 0 {
		progress = 0
	} else if progress > 100 {
		progress = 100
	}

	appwriteReq := map[string]interface{}{
		"name":        req.Title,
		"description": req.Subtitle,
		"categoryId":  req.Category,
		"status":      status,
		"progress":    fmt.Sprintf("%d", progress),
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

	doc, err := s.Databases.CreateDocument(
		s.Config.DatabaseID,
		s.Config.ColProjects,
		"unique()",
		appwriteReq,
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

	if v, ok := req["progress"]; ok {
		switch val := v.(type) {
		case float64:
			p := int(val)
			if p < 0 {
				p = 0
			} else if p > 100 {
				p = 100
			}
			updateData["progress"] = fmt.Sprintf("%d", p)
		case int:
			p := val
			if p < 0 {
				p = 0
			} else if p > 100 {
				p = 100
			}
			updateData["progress"] = fmt.Sprintf("%d", p)
		case string:
			updateData["progress"] = val
		}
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
