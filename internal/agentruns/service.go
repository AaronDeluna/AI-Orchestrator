package agentruns

import (
	"context"
	"time"

	"ai-kanban/internal/model"

	"github.com/google/uuid"
)

type Store interface {
	CreateAgentRun(ctx context.Context, run model.AgentRun) (model.AgentRun, error)
	ListAgentRunsByTaskID(ctx context.Context, taskID uuid.UUID) ([]model.AgentRun, error)
	GetAgentRunByID(ctx context.Context, id uuid.UUID) (model.AgentRun, error)
	UpdateAgentRun(ctx context.Context, run model.AgentRun) (model.AgentRun, error)
}

type Service struct {
	store Store
}

func NewService(store Store) *Service {
	return &Service{store: store}
}

func (s *Service) CreatePending(ctx context.Context, task model.Task, project model.Project) (model.AgentRun, error) {
	now := time.Now().UTC()
	run := model.AgentRun{
		ID:            uuid.New(),
		TaskID:        task.ID,
		ProjectID:     project.ID,
		Status:        model.AgentRunStatusPending,
		GitHubOwner:   project.GitHubOwner,
		GitHubRepo:    project.GitHubRepo,
		RepositoryURL: project.RepositoryURL,
		TargetBranch:  task.TargetBranch,
		AgentType:     task.AgentType,
		CreatedAt:     now,
		UpdatedAt:     now,
	}
	return s.store.CreateAgentRun(ctx, run)
}

func (s *Service) ListByTask(ctx context.Context, taskID uuid.UUID) ([]model.AgentRun, error) {
	return s.store.ListAgentRunsByTaskID(ctx, taskID)
}

func (s *Service) Get(ctx context.Context, id uuid.UUID) (model.AgentRun, error) {
	return s.store.GetAgentRunByID(ctx, id)
}

func (s *Service) Update(ctx context.Context, run model.AgentRun) (model.AgentRun, error) {
	return s.store.UpdateAgentRun(ctx, run)
}
