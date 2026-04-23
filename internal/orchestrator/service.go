package orchestrator

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"ai-kanban/internal/github"
	"ai-kanban/internal/model"
	"ai-kanban/internal/prompt"
	"ai-kanban/internal/storage"
	"ai-kanban/internal/tasks"

	"github.com/google/uuid"
)

type ProjectStore interface {
	GetProjectByID(ctx context.Context, id uuid.UUID) (model.Project, error)
}

type TaskStore interface {
	GetTaskByID(ctx context.Context, id uuid.UUID) (model.Task, error)
	UpdateTask(ctx context.Context, task model.Task) (model.Task, error)
}

type AgentRunStore interface {
	CreateAgentRun(ctx context.Context, run model.AgentRun) (model.AgentRun, error)
	GetAgentRunByID(ctx context.Context, id uuid.UUID) (model.AgentRun, error)
	UpdateAgentRun(ctx context.Context, run model.AgentRun) (model.AgentRun, error)
}

type InstallationStore interface {
	GetInstallationByID(ctx context.Context, id uuid.UUID) (model.GitHubInstallation, error)
}

type WorkflowDispatcher interface {
	DispatchWorkflow(ctx context.Context, installationID int64, runnerOwner, runnerRepo, workflowFile, ref string, inputs github.DispatchInputs) error
}

type Config struct {
	RunnerGitHubOwner   string
	RunnerGitHubRepo    string
	RunnerWorkflowFile  string
	RunnerWorkflowRef   string
	PublicBaseURL       string
	AgentCallbackSecret string
}

type Service struct {
	tx            storage.TxManager
	tasks         TaskStore
	projects      ProjectStore
	agentRuns     AgentRunStore
	installations InstallationStore
	dispatcher    WorkflowDispatcher
	logger        *slog.Logger
	cfg           Config
}

type Result struct {
	Task     model.Task     `json:"task"`
	AgentRun model.AgentRun `json:"agent_run"`
}

func NewService(tx storage.TxManager, tasks TaskStore, projects ProjectStore, agentRuns AgentRunStore, installations InstallationStore, dispatcher WorkflowDispatcher, logger *slog.Logger, cfg Config) *Service {
	return &Service{
		tx:            tx,
		tasks:         tasks,
		projects:      projects,
		agentRuns:     agentRuns,
		installations: installations,
		dispatcher:    dispatcher,
		logger:        logger,
		cfg:           cfg,
	}
}

func (s *Service) StartForTask(ctx context.Context, taskID uuid.UUID) (Result, error) {
	var result Result
	err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		task, err := s.tasks.GetTaskByID(ctx, taskID)
		if err != nil {
			return err
		}
		project, err := s.projects.GetProjectByID(ctx, task.ProjectID)
		if err != nil {
			return err
		}
		if !tasks.CanTransition(task.Status, model.TaskStatusReadyForAI) {
			return fmt.Errorf("%w: %s -> %s", model.ErrInvalidStatus, task.Status, model.TaskStatusReadyForAI)
		}
		if err := tasks.ValidateForAIRun(task, project); err != nil {
			return err
		}
		if project.GitHubInstallationID == nil {
			return fmt.Errorf("%w: github_installation_id is required", model.ErrValidation)
		}
		installation, err := s.installations.GetInstallationByID(ctx, *project.GitHubInstallationID)
		if err != nil {
			return err
		}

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
		run, err = s.agentRuns.CreateAgentRun(ctx, run)
		if err != nil {
			return err
		}

		inputs := github.DispatchInputs{
			TaskID:        task.ID.String(),
			AgentRunID:    run.ID.String(),
			GitHubOwner:   project.GitHubOwner,
			GitHubRepo:    project.GitHubRepo,
			RepositoryURL: project.RepositoryURL,
			TargetBranch:  task.TargetBranch,
			AgentType:     task.AgentType,
			CallbackURL:   s.cfg.PublicBaseURL + "/callbacks/github-actions/agent-run",
			TaskPrompt:    prompt.BuildTaskPrompt(task, run),
		}

		if err := s.dispatcher.DispatchWorkflow(ctx, installation.InstallationID, s.cfg.RunnerGitHubOwner, s.cfg.RunnerGitHubRepo, s.cfg.RunnerWorkflowFile, s.cfg.RunnerWorkflowRef, inputs); err != nil {
			run.Status = model.AgentRunStatusFailed
			run.ErrorMessage = err.Error()
			finished := time.Now().UTC()
			run.FinishedAt = &finished
			run, _ = s.agentRuns.UpdateAgentRun(ctx, run)

			task.Status = model.TaskStatusFailed
			task, _ = s.tasks.UpdateTask(ctx, task)
			result = Result{Task: task, AgentRun: run}
			s.logger.Error("workflow dispatch failed", "task_id", task.ID, "agent_run_id", run.ID, "error", err.Error())
			return nil
		}

		run.Status = model.AgentRunStatusDispatched
		run.StartedAt = ptrTime(time.Now().UTC())
		run, err = s.agentRuns.UpdateAgentRun(ctx, run)
		if err != nil {
			return err
		}
		task.Status = model.TaskStatusAIWorking
		task, err = s.tasks.UpdateTask(ctx, task)
		if err != nil {
			return err
		}
		result = Result{Task: task, AgentRun: run}
		s.logger.Info("workflow dispatched", "task_id", task.ID, "agent_run_id", run.ID, "status", run.Status)
		return nil
	})
	return result, err
}

type CallbackPayload struct {
	AgentRunID          uuid.UUID `json:"agent_run_id"`
	Status              string    `json:"status"`
	BranchName          string    `json:"branch_name"`
	PullRequestURL      string    `json:"pull_request_url"`
	GitHubWorkflowRunID string    `json:"github_workflow_run_id"`
	GitHubWorkflowURL   string    `json:"github_workflow_url"`
	ErrorMessage        string    `json:"error_message"`
}

func (s *Service) HandleCallback(ctx context.Context, payload CallbackPayload) (Result, error) {
	var result Result
	err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		run, err := s.agentRuns.GetAgentRunByID(ctx, payload.AgentRunID)
		if err != nil {
			return err
		}
		task, err := s.tasks.GetTaskByID(ctx, run.TaskID)
		if err != nil {
			return err
		}
		now := time.Now().UTC()
		run.FinishedAt = &now

		switch payload.Status {
		case string(model.AgentRunStatusPRCreated):
			run.Status = model.AgentRunStatusPRCreated
			run.BranchName = payload.BranchName
			run.PullRequestURL = payload.PullRequestURL
			run.GitHubWorkflowRunID = payload.GitHubWorkflowRunID
			run.GitHubWorkflowURL = payload.GitHubWorkflowURL
			task.Status = model.TaskStatusPRCreated
		case string(model.AgentRunStatusFailed):
			run.Status = model.AgentRunStatusFailed
			run.ErrorMessage = payload.ErrorMessage
			task.Status = model.TaskStatusFailed
		default:
			return fmt.Errorf("%w: callback status is invalid", model.ErrValidation)
		}

		run, err = s.agentRuns.UpdateAgentRun(ctx, run)
		if err != nil {
			return err
		}
		task, err = s.tasks.UpdateTask(ctx, task)
		if err != nil {
			return err
		}
		result = Result{Task: task, AgentRun: run}
		s.logger.Info("callback handled", "task_id", task.ID, "agent_run_id", run.ID, "status", payload.Status)
		return nil
	})
	return result, err
}

func ptrTime(value time.Time) *time.Time {
	return &value
}
