package services

import (
	"fmt"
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

	var projects []models.Project
	for _, doc := range response.Documents {
		var project models.Project
		if err := doc.Decode(&project); err == nil {
			project.ID = doc.Id
			projects = append(projects, project)
		} else {
			fmt.Printf("Warning: Failed to decode project %s: %v\n", doc.Id, err)
		}
	}

	return projects, nil
}

func (s *ProjectsService) CreateProject(req models.Project) (*models.Project, error) {
	data := map[string]interface{}{
		"title":    req.Title,
		"category": req.Category,
		"progress": req.Progress,
		"status":   req.Status,
	}
	if req.Subtitle != "" {
		data["subtitle"] = req.Subtitle
	}

	doc, err := s.Databases.CreateDocument(
		s.Config.DatabaseID,
		s.Config.ColProjects,
		"unique()",
		data,
	)
	if err != nil {
		return nil, err
	}

	var newProject models.Project
	if err := doc.Decode(&newProject); err == nil {
		newProject.ID = doc.Id
		return &newProject, nil
	}
	return nil, fmt.Errorf("failed to decode newly created project: %v", err)
}
