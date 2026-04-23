package tasks

import (
	"context"
	"fmt"
	"strings"
	"time"

	"ai-kanban/internal/model"

	"github.com/google/uuid"
)

type TaskStore interface {
	CreateTask(ctx context.Context, task model.Task) (model.Task, error)
	ListTasksByProjectID(ctx context.Context, projectID uuid.UUID) ([]model.Task, error)
	GetTaskByID(ctx context.Context, id uuid.UUID) (model.Task, error)
	UpdateTask(ctx context.Context, task model.Task) (model.Task, error)
	UpdateTaskStatus(ctx context.Context, id uuid.UUID, status model.TaskStatus) (model.Task, error)
}

type ProjectReader interface {
	GetProjectByID(ctx context.Context, id uuid.UUID) (model.Project, error)
}

type Service struct {
	tasks    TaskStore
	projects ProjectReader
}

func NewService(tasks TaskStore, projects ProjectReader) *Service {
	return &Service{tasks: tasks, projects: projects}
}

type CreateInput struct {
	ProjectID          uuid.UUID
	Title              string
	Description        string
	TargetBranch       string
	AgentType          string
	AcceptanceCriteria string
	Constraints        string
	Priority           string
}

func (s *Service) Create(ctx context.Context, project model.Project, input CreateInput) (model.Task, error) {
	if strings.TrimSpace(input.Title) == "" {
		return model.Task{}, fmt.Errorf("%w: title is required", model.ErrValidation)
	}
	targetBranch := input.TargetBranch
	if strings.TrimSpace(targetBranch) == "" {
		targetBranch = project.DefaultBranch
	}
	agentType := input.AgentType
	if strings.TrimSpace(agentType) == "" {
		agentType = project.DefaultAgentType
	}
	now := time.Now().UTC()
	task := model.Task{
		ID:                 uuid.New(),
		ProjectID:          project.ID,
		Title:              input.Title,
		Description:        input.Description,
		Status:             model.TaskStatusBacklog,
		TargetBranch:       targetBranch,
		AgentType:          agentType,
		AcceptanceCriteria: input.AcceptanceCriteria,
		Constraints:        input.Constraints,
		Priority:           input.Priority,
		CreatedAt:          now,
		UpdatedAt:          now,
	}
	return s.tasks.CreateTask(ctx, task)
}

func (s *Service) ListByProject(ctx context.Context, projectID uuid.UUID) ([]model.Task, error) {
	return s.tasks.ListTasksByProjectID(ctx, projectID)
}

func (s *Service) Get(ctx context.Context, taskID uuid.UUID) (model.Task, error) {
	return s.tasks.GetTaskByID(ctx, taskID)
}

func (s *Service) Update(ctx context.Context, task model.Task, input UpdateInput) (model.Task, error) {
	if task.Status == model.TaskStatusAIWorking {
		return model.Task{}, fmt.Errorf("%w: cannot edit task in AI_WORKING", model.ErrConflict)
	}
	if input.Title != nil {
		task.Title = *input.Title
	}
	if input.Description != nil {
		task.Description = *input.Description
	}
	if input.TargetBranch != nil {
		task.TargetBranch = *input.TargetBranch
	}
	if input.AgentType != nil {
		task.AgentType = *input.AgentType
	}
	if input.AcceptanceCriteria != nil {
		task.AcceptanceCriteria = *input.AcceptanceCriteria
	}
	if input.Constraints != nil {
		task.Constraints = *input.Constraints
	}
	if input.Priority != nil {
		task.Priority = *input.Priority
	}
	return s.tasks.UpdateTask(ctx, task)
}

func (s *Service) UpdateStatus(ctx context.Context, task model.Task, status model.TaskStatus) (model.Task, error) {
	if !CanTransition(task.Status, status) {
		return model.Task{}, fmt.Errorf("%w: %s -> %s", model.ErrInvalidStatus, task.Status, status)
	}
	return s.tasks.UpdateTaskStatus(ctx, task.ID, status)
}

type UpdateInput struct {
	Title              *string
	Description        *string
	TargetBranch       *string
	AgentType          *string
	AcceptanceCriteria *string
	Constraints        *string
	Priority           *string
}
