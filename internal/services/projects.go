package services

import (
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
		}
	}

	return projects, nil
}
