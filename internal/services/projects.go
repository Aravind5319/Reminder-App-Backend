package services

import (
	"fmt"
	"strconv"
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

	var projects []models.Project
	for i, appProject := range customList.Documents {
		progressInt, _ := strconv.Atoi(appProject.Progress)
		status := appProject.Status
		if status == "ongoing" || status == "Ongoing" || status == "" {
			status = "Active"
		}

		projects = append(projects, models.Project{
			ID:         response.Documents[i].Id,
			Title:      appProject.Name,
			Subtitle:   appProject.Description,
			Category:   appProject.CategoryID,
			Status:     status,
			Progress:   progressInt,
			StartDate:  appProject.StartDate,
			TargetDate: appProject.TargetDate,
			Thumbnail:  appProject.Thumbnail,
		})
	}

	return projects, nil
}

func (s *ProjectsService) CreateProject(req models.Project) (*models.Project, error) {
	appwriteReq := map[string]interface{}{
		"name":        req.Title,
		"description": req.Subtitle,
		"categoryId":  req.Category,
		"status":      req.Status,
		"progress":    fmt.Sprintf("%d", req.Progress),
	}

	if req.StartDate != "" {
		appwriteReq["startDate"] = formatToAppwriteDate(req.StartDate)
	}
	if req.TargetDate != "" {
		appwriteReq["targetDate"] = formatToAppwriteDate(req.TargetDate)
	}
	if req.Thumbnail != "" {
		appwriteReq["thumbnail"] = req.Thumbnail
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

	progressInt, _ := strconv.Atoi(newAppProject.Progress)
	createdProject := &models.Project{
		ID:         doc.Id,
		Title:      newAppProject.Name,
		Subtitle:   newAppProject.Description,
		Category:   newAppProject.CategoryID,
		Status:     newAppProject.Status,
		Progress:   progressInt,
		StartDate:  newAppProject.StartDate,
		TargetDate: newAppProject.TargetDate,
		Thumbnail:  newAppProject.Thumbnail,
	}

	return createdProject, nil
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

	progress := 0
	fmt.Sscanf(p.Progress, "%d", &progress)

	return &models.Project{
		ID:         doc.Id,
		Title:      p.Name,
		Subtitle:   p.Description,
		Category:   p.CategoryID,
		Status:     p.Status,
		Progress:   progress,
		StartDate:  p.StartDate,
		TargetDate: p.TargetDate,
		Thumbnail:  p.Thumbnail,
	}, nil
}

func (s *ProjectsService) UpdateProject(id string, req map[string]interface{}) (*models.Project, error) {
	doc, err := s.Databases.UpdateDocument(
		s.Config.DatabaseID,
		s.Config.ColProjects,
		id,
		s.Databases.WithUpdateDocumentData(req),
	)
	if err != nil {
		return nil, err
	}

	var p models.AppwriteProject
	if err := doc.Decode(&p); err != nil {
		return nil, err
	}

	progress := 0
	fmt.Sscanf(p.Progress, "%d", &progress)

	return &models.Project{
		ID:         doc.Id,
		Title:      p.Name,
		Subtitle:   p.Description,
		Category:   p.CategoryID,
		Status:     p.Status,
		Progress:   progress,
		StartDate:  p.StartDate,
		TargetDate: p.TargetDate,
		Thumbnail:  p.Thumbnail,
	}, nil
}

func formatToAppwriteDate(dateStr string) string {
	// If it's just YYYY-MM-DD, convert to ISO8601
	if len(dateStr) == 10 {
		return dateStr + "T00:00:00.000Z"
	}
	return dateStr
}
