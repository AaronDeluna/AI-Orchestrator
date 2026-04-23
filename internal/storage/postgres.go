package storage

import (
	"context"
	"errors"
	"fmt"
	"time"

	"ai-kanban/internal/model"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ctxKey string

const txKey ctxKey = "tx"

type Postgres struct {
	pool *pgxpool.Pool
}

func NewPostgres(ctx context.Context, databaseURL string) (*Postgres, error) {
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return nil, err
	}
	return &Postgres{pool: pool}, nil
}

func (p *Postgres) Close() {
	p.pool.Close()
}

func (p *Postgres) WithinTx(ctx context.Context, fn func(ctx context.Context) error) error {
	tx, err := p.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	txCtx := context.WithValue(ctx, txKey, tx)
	if err := fn(txCtx); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (p *Postgres) db(ctx context.Context) queryable {
	if tx, ok := ctx.Value(txKey).(pgx.Tx); ok {
		return tx
	}
	return p.pool
}

type queryable interface {
	Query(context.Context, string, ...any) (pgx.Rows, error)
	QueryRow(context.Context, string, ...any) pgx.Row
	Exec(context.Context, string, ...any) (pgconn.CommandTag, error)
}

func (p *Postgres) UpsertDevUser(ctx context.Context, email, name string) (model.User, error) {
	now := time.Now().UTC()
	user := model.User{ID: uuid.New(), Email: email, Name: name, CreatedAt: now, UpdatedAt: now}
	query := `
INSERT INTO users (id, email, name, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (email) DO UPDATE
SET name = EXCLUDED.name, updated_at = EXCLUDED.updated_at
RETURNING id, email, name, github_user_id, avatar_url, created_at, updated_at`
	err := scanUser(p.db(ctx).QueryRow(ctx, query, user.ID, user.Email, user.Name, user.CreatedAt, user.UpdatedAt), &user)
	return user, mapDBError(err)
}

func (p *Postgres) GetByID(ctx context.Context, id uuid.UUID) (model.User, error) {
	var user model.User
	query := `SELECT id, email, name, github_user_id, avatar_url, created_at, updated_at FROM users WHERE id = $1`
	err := scanUser(p.db(ctx).QueryRow(ctx, query, id), &user)
	return user, mapDBError(err)
}

func (p *Postgres) CreateInstallation(ctx context.Context, installation model.GitHubInstallation) (model.GitHubInstallation, error) {
	query := `
INSERT INTO github_installations (id, user_id, installation_id, account_login, account_type, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING id, user_id, installation_id, account_login, account_type, created_at, updated_at`
	err := scanInstallation(p.db(ctx).QueryRow(ctx, query,
		installation.ID, installation.UserID, installation.InstallationID, installation.AccountLogin, installation.AccountType, installation.CreatedAt, installation.UpdatedAt), &installation)
	return installation, mapDBError(err)
}

func (p *Postgres) ListInstallationsByUserID(ctx context.Context, userID uuid.UUID) ([]model.GitHubInstallation, error) {
	query := `SELECT id, user_id, installation_id, account_login, account_type, created_at, updated_at FROM github_installations WHERE user_id = $1 ORDER BY created_at DESC`
	rows, err := p.db(ctx).Query(ctx, query, userID)
	if err != nil {
		return nil, mapDBError(err)
	}
	defer rows.Close()
	var items []model.GitHubInstallation
	for rows.Next() {
		var item model.GitHubInstallation
		if err := scanInstallation(rows, &item); err != nil {
			return nil, mapDBError(err)
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (p *Postgres) GetInstallationByID(ctx context.Context, id uuid.UUID) (model.GitHubInstallation, error) {
	var item model.GitHubInstallation
	query := `SELECT id, user_id, installation_id, account_login, account_type, created_at, updated_at FROM github_installations WHERE id = $1`
	err := scanInstallation(p.db(ctx).QueryRow(ctx, query, id), &item)
	return item, mapDBError(err)
}

func (p *Postgres) CreateProject(ctx context.Context, project model.Project) (model.Project, error) {
	query := `
INSERT INTO projects (id, user_id, github_installation_id, name, github_owner, github_repo, repository_url, default_branch, default_agent_type, status, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
RETURNING id, user_id, github_installation_id, name, github_owner, github_repo, repository_url, default_branch, default_agent_type, status, created_at, updated_at`
	err := scanProject(p.db(ctx).QueryRow(ctx, query,
		project.ID, project.UserID, project.GitHubInstallationID, project.Name, project.GitHubOwner, project.GitHubRepo, project.RepositoryURL, project.DefaultBranch, project.DefaultAgentType, project.Status, project.CreatedAt, project.UpdatedAt), &project)
	return project, mapDBError(err)
}

func (p *Postgres) ListProjectsByUserID(ctx context.Context, userID uuid.UUID) ([]model.Project, error) {
	query := `SELECT id, user_id, github_installation_id, name, github_owner, github_repo, repository_url, default_branch, default_agent_type, status, created_at, updated_at FROM projects WHERE user_id = $1 ORDER BY created_at DESC`
	rows, err := p.db(ctx).Query(ctx, query, userID)
	if err != nil {
		return nil, mapDBError(err)
	}
	defer rows.Close()
	var items []model.Project
	for rows.Next() {
		var item model.Project
		if err := scanProject(rows, &item); err != nil {
			return nil, mapDBError(err)
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (p *Postgres) GetProjectByID(ctx context.Context, id uuid.UUID) (model.Project, error) {
	var item model.Project
	query := `SELECT id, user_id, github_installation_id, name, github_owner, github_repo, repository_url, default_branch, default_agent_type, status, created_at, updated_at FROM projects WHERE id = $1`
	err := scanProject(p.db(ctx).QueryRow(ctx, query, id), &item)
	return item, mapDBError(err)
}

func (p *Postgres) CreateTask(ctx context.Context, task model.Task) (model.Task, error) {
	query := `
INSERT INTO tasks (id, project_id, title, description, status, target_branch, agent_type, acceptance_criteria, constraints, priority, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
RETURNING id, project_id, title, description, status, target_branch, agent_type, acceptance_criteria, constraints, priority, created_at, updated_at`
	err := scanTask(p.db(ctx).QueryRow(ctx, query,
		task.ID, task.ProjectID, task.Title, task.Description, task.Status, task.TargetBranch, task.AgentType, task.AcceptanceCriteria, task.Constraints, task.Priority, task.CreatedAt, task.UpdatedAt), &task)
	return task, mapDBError(err)
}

func (p *Postgres) ListTasksByProjectID(ctx context.Context, projectID uuid.UUID) ([]model.Task, error) {
	query := `SELECT id, project_id, title, description, status, target_branch, agent_type, acceptance_criteria, constraints, priority, created_at, updated_at FROM tasks WHERE project_id = $1 ORDER BY created_at DESC`
	rows, err := p.db(ctx).Query(ctx, query, projectID)
	if err != nil {
		return nil, mapDBError(err)
	}
	defer rows.Close()
	var items []model.Task
	for rows.Next() {
		var item model.Task
		if err := scanTask(rows, &item); err != nil {
			return nil, mapDBError(err)
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (p *Postgres) GetTaskByID(ctx context.Context, id uuid.UUID) (model.Task, error) {
	var item model.Task
	query := `SELECT id, project_id, title, description, status, target_branch, agent_type, acceptance_criteria, constraints, priority, created_at, updated_at FROM tasks WHERE id = $1`
	err := scanTask(p.db(ctx).QueryRow(ctx, query, id), &item)
	return item, mapDBError(err)
}

func (p *Postgres) UpdateTask(ctx context.Context, task model.Task) (model.Task, error) {
	task.UpdatedAt = time.Now().UTC()
	query := `
UPDATE tasks
SET title = $2, description = $3, status = $4, target_branch = $5, agent_type = $6, acceptance_criteria = $7, constraints = $8, priority = $9, updated_at = $10
WHERE id = $1
RETURNING id, project_id, title, description, status, target_branch, agent_type, acceptance_criteria, constraints, priority, created_at, updated_at`
	err := scanTask(p.db(ctx).QueryRow(ctx, query,
		task.ID, task.Title, task.Description, task.Status, task.TargetBranch, task.AgentType, task.AcceptanceCriteria, task.Constraints, task.Priority, task.UpdatedAt), &task)
	return task, mapDBError(err)
}

func (p *Postgres) UpdateTaskStatus(ctx context.Context, id uuid.UUID, status model.TaskStatus) (model.Task, error) {
	query := `
UPDATE tasks SET status = $2, updated_at = $3
WHERE id = $1
RETURNING id, project_id, title, description, status, target_branch, agent_type, acceptance_criteria, constraints, priority, created_at, updated_at`
	var task model.Task
	err := scanTask(p.db(ctx).QueryRow(ctx, query, id, status, time.Now().UTC()), &task)
	return task, mapDBError(err)
}

func (p *Postgres) CreateAgentRun(ctx context.Context, run model.AgentRun) (model.AgentRun, error) {
	query := `
INSERT INTO agent_runs (id, task_id, project_id, status, github_owner, github_repo, repository_url, target_branch, agent_type, branch_name, pull_request_url, github_workflow_run_id, github_workflow_url, error_message, started_at, finished_at, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18)
RETURNING id, task_id, project_id, status, github_owner, github_repo, repository_url, target_branch, agent_type, branch_name, pull_request_url, github_workflow_run_id, github_workflow_url, error_message, started_at, finished_at, created_at, updated_at`
	err := scanAgentRun(p.db(ctx).QueryRow(ctx, query,
		run.ID, run.TaskID, run.ProjectID, run.Status, run.GitHubOwner, run.GitHubRepo, run.RepositoryURL, run.TargetBranch, run.AgentType, nullIfEmpty(run.BranchName), nullIfEmpty(run.PullRequestURL), nullIfEmpty(run.GitHubWorkflowRunID), nullIfEmpty(run.GitHubWorkflowURL), nullIfEmpty(run.ErrorMessage), run.StartedAt, run.FinishedAt, run.CreatedAt, run.UpdatedAt), &run)
	return run, mapDBError(err)
}

func (p *Postgres) ListAgentRunsByTaskID(ctx context.Context, taskID uuid.UUID) ([]model.AgentRun, error) {
	query := `SELECT id, task_id, project_id, status, github_owner, github_repo, repository_url, target_branch, agent_type, branch_name, pull_request_url, github_workflow_run_id, github_workflow_url, error_message, started_at, finished_at, created_at, updated_at FROM agent_runs WHERE task_id = $1 ORDER BY created_at DESC`
	rows, err := p.db(ctx).Query(ctx, query, taskID)
	if err != nil {
		return nil, mapDBError(err)
	}
	defer rows.Close()
	var items []model.AgentRun
	for rows.Next() {
		var item model.AgentRun
		if err := scanAgentRun(rows, &item); err != nil {
			return nil, mapDBError(err)
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (p *Postgres) GetAgentRunByID(ctx context.Context, id uuid.UUID) (model.AgentRun, error) {
	var item model.AgentRun
	query := `SELECT id, task_id, project_id, status, github_owner, github_repo, repository_url, target_branch, agent_type, branch_name, pull_request_url, github_workflow_run_id, github_workflow_url, error_message, started_at, finished_at, created_at, updated_at FROM agent_runs WHERE id = $1`
	err := scanAgentRun(p.db(ctx).QueryRow(ctx, query, id), &item)
	return item, mapDBError(err)
}

func (p *Postgres) UpdateAgentRun(ctx context.Context, run model.AgentRun) (model.AgentRun, error) {
	run.UpdatedAt = time.Now().UTC()
	query := `
UPDATE agent_runs
SET status = $2, branch_name = $3, pull_request_url = $4, github_workflow_run_id = $5, github_workflow_url = $6, error_message = $7, started_at = $8, finished_at = $9, updated_at = $10
WHERE id = $1
RETURNING id, task_id, project_id, status, github_owner, github_repo, repository_url, target_branch, agent_type, branch_name, pull_request_url, github_workflow_run_id, github_workflow_url, error_message, started_at, finished_at, created_at, updated_at`
	err := scanAgentRun(p.db(ctx).QueryRow(ctx, query,
		run.ID, run.Status, nullIfEmpty(run.BranchName), nullIfEmpty(run.PullRequestURL), nullIfEmpty(run.GitHubWorkflowRunID), nullIfEmpty(run.GitHubWorkflowURL), nullIfEmpty(run.ErrorMessage), run.StartedAt, run.FinishedAt, run.UpdatedAt), &run)
	return run, mapDBError(err)
}

func scanUser(row interface{ Scan(...any) error }, user *model.User) error {
	return row.Scan(&user.ID, &user.Email, &user.Name, &user.GitHubUserID, &user.AvatarURL, &user.CreatedAt, &user.UpdatedAt)
}

func scanInstallation(row interface{ Scan(...any) error }, item *model.GitHubInstallation) error {
	return row.Scan(&item.ID, &item.UserID, &item.InstallationID, &item.AccountLogin, &item.AccountType, &item.CreatedAt, &item.UpdatedAt)
}

func scanProject(row interface{ Scan(...any) error }, item *model.Project) error {
	return row.Scan(&item.ID, &item.UserID, &item.GitHubInstallationID, &item.Name, &item.GitHubOwner, &item.GitHubRepo, &item.RepositoryURL, &item.DefaultBranch, &item.DefaultAgentType, &item.Status, &item.CreatedAt, &item.UpdatedAt)
}

func scanTask(row interface{ Scan(...any) error }, item *model.Task) error {
	return row.Scan(&item.ID, &item.ProjectID, &item.Title, &item.Description, &item.Status, &item.TargetBranch, &item.AgentType, &item.AcceptanceCriteria, &item.Constraints, &item.Priority, &item.CreatedAt, &item.UpdatedAt)
}

func scanAgentRun(row interface{ Scan(...any) error }, item *model.AgentRun) error {
	return row.Scan(&item.ID, &item.TaskID, &item.ProjectID, &item.Status, &item.GitHubOwner, &item.GitHubRepo, &item.RepositoryURL, &item.TargetBranch, &item.AgentType, &item.BranchName, &item.PullRequestURL, &item.GitHubWorkflowRunID, &item.GitHubWorkflowURL, &item.ErrorMessage, &item.StartedAt, &item.FinishedAt, &item.CreatedAt, &item.UpdatedAt)
}

func mapDBError(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("%w: record not found", model.ErrNotFound)
	}
	return err
}

func nullIfEmpty(value string) any {
	if value == "" {
		return nil
	}
	return value
}
