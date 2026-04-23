package storage

import (
	"context"

	"ai-kanban/internal/model"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type UserRepository interface {
	UpsertDevUser(ctx context.Context, email, name string) (model.User, error)
	GetByID(ctx context.Context, id uuid.UUID) (model.User, error)
}

type GitHubInstallationRepository interface {
	CreateInstallation(ctx context.Context, installation model.GitHubInstallation) (model.GitHubInstallation, error)
	ListInstallationsByUserID(ctx context.Context, userID uuid.UUID) ([]model.GitHubInstallation, error)
	GetInstallationByID(ctx context.Context, id uuid.UUID) (model.GitHubInstallation, error)
}

type ProjectRepository interface {
	CreateProject(ctx context.Context, project model.Project) (model.Project, error)
	ListProjectsByUserID(ctx context.Context, userID uuid.UUID) ([]model.Project, error)
	GetProjectByID(ctx context.Context, id uuid.UUID) (model.Project, error)
}

type TaskRepository interface {
	CreateTask(ctx context.Context, task model.Task) (model.Task, error)
	ListTasksByProjectID(ctx context.Context, projectID uuid.UUID) ([]model.Task, error)
	GetTaskByID(ctx context.Context, id uuid.UUID) (model.Task, error)
	UpdateTask(ctx context.Context, task model.Task) (model.Task, error)
	UpdateTaskStatus(ctx context.Context, id uuid.UUID, status model.TaskStatus) (model.Task, error)
}

type AgentRunRepository interface {
	CreateAgentRun(ctx context.Context, run model.AgentRun) (model.AgentRun, error)
	ListAgentRunsByTaskID(ctx context.Context, taskID uuid.UUID) ([]model.AgentRun, error)
	GetAgentRunByID(ctx context.Context, id uuid.UUID) (model.AgentRun, error)
	UpdateAgentRun(ctx context.Context, run model.AgentRun) (model.AgentRun, error)
}

type TxManager interface {
	WithinTx(ctx context.Context, fn func(ctx context.Context) error) error
}

type DBTX interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}
