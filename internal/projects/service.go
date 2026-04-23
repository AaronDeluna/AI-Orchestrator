package projects

import (
	"context"
	"fmt"
	"strings"
	"time"

	"ai-kanban/internal/model"

	"github.com/google/uuid"
)

type ProjectStore interface {
	CreateProject(ctx context.Context, project model.Project) (model.Project, error)
	ListProjectsByUserID(ctx context.Context, userID uuid.UUID) ([]model.Project, error)
	GetProjectByID(ctx context.Context, id uuid.UUID) (model.Project, error)
}

type InstallationStore interface {
	GetInstallationByID(ctx context.Context, id uuid.UUID) (model.GitHubInstallation, error)
}

type Service struct {
	projects      ProjectStore
	installations InstallationStore
	allowedOwners []string
}

func NewService(projects ProjectStore, installations InstallationStore, allowedOwners []string) *Service {
	return &Service{projects: projects, installations: installations, allowedOwners: allowedOwners}
}

func (s *Service) Create(ctx context.Context, userID uuid.UUID, req CreateInput) (model.Project, error) {
	if strings.TrimSpace(req.Name) == "" {
		return model.Project{}, fmt.Errorf("%w: name is required", model.ErrValidation)
	}
	if strings.TrimSpace(req.GitHubRepo) == "" {
		return model.Project{}, fmt.Errorf("%w: github_repo is required", model.ErrValidation)
	}
	if err := ValidateAllowedOwner(req.GitHubOwner, s.allowedOwners); err != nil {
		return model.Project{}, err
	}
	if err := ValidateRepositoryURL(req.RepositoryURL); err != nil {
		return model.Project{}, err
	}
	if strings.TrimSpace(req.DefaultBranch) == "" {
		return model.Project{}, fmt.Errorf("%w: default_branch is required", model.ErrValidation)
	}
	if strings.TrimSpace(req.DefaultAgentType) == "" {
		return model.Project{}, fmt.Errorf("%w: default_agent_type is required", model.ErrValidation)
	}
	if req.GitHubInstallationID != nil {
		installation, err := s.installations.GetInstallationByID(ctx, *req.GitHubInstallationID)
		if err != nil {
			return model.Project{}, err
		}
		if installation.UserID != userID {
			return model.Project{}, fmt.Errorf("%w: installation does not belong to user", model.ErrForbidden)
		}
	}
	now := time.Now().UTC()
	project := model.Project{
		ID:                   uuid.New(),
		UserID:               userID,
		GitHubInstallationID: req.GitHubInstallationID,
		Name:                 req.Name,
		GitHubOwner:          req.GitHubOwner,
		GitHubRepo:           req.GitHubRepo,
		RepositoryURL:        req.RepositoryURL,
		DefaultBranch:        req.DefaultBranch,
		DefaultAgentType:     req.DefaultAgentType,
		Status:               model.ProjectStatusActive,
		CreatedAt:            now,
		UpdatedAt:            now,
	}
	return s.projects.CreateProject(ctx, project)
}

func (s *Service) List(ctx context.Context, userID uuid.UUID) ([]model.Project, error) {
	return s.projects.ListProjectsByUserID(ctx, userID)
}

func (s *Service) GetOwned(ctx context.Context, userID, projectID uuid.UUID) (model.Project, error) {
	project, err := s.projects.GetProjectByID(ctx, projectID)
	if err != nil {
		return model.Project{}, err
	}
	if project.UserID != userID {
		return model.Project{}, fmt.Errorf("%w: project does not belong to user", model.ErrForbidden)
	}
	return project, nil
}

type CreateInput struct {
	Name                 string
	GitHubInstallationID *uuid.UUID
	GitHubOwner          string
	GitHubRepo           string
	RepositoryURL        string
	DefaultBranch        string
	DefaultAgentType     string
}
