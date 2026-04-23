package model

import (
	"time"

	"github.com/google/uuid"
)

type ProjectStatus string
type TaskStatus string
type AgentRunStatus string

const (
	ProjectStatusActive   ProjectStatus = "ACTIVE"
	ProjectStatusArchived ProjectStatus = "ARCHIVED"
)

const (
	TaskStatusBacklog     TaskStatus = "BACKLOG"
	TaskStatusReadyForAI  TaskStatus = "READY_FOR_AI"
	TaskStatusAIWorking   TaskStatus = "AI_WORKING"
	TaskStatusPRCreated   TaskStatus = "PR_CREATED"
	TaskStatusHumanReview TaskStatus = "HUMAN_REVIEW"
	TaskStatusDone        TaskStatus = "DONE"
	TaskStatusFailed      TaskStatus = "FAILED"
)

const (
	AgentRunStatusPending    AgentRunStatus = "PENDING"
	AgentRunStatusDispatched AgentRunStatus = "DISPATCHED"
	AgentRunStatusRunning    AgentRunStatus = "RUNNING"
	AgentRunStatusPRCreated  AgentRunStatus = "PR_CREATED"
	AgentRunStatusFailed     AgentRunStatus = "FAILED"
	AgentRunStatusCancelled  AgentRunStatus = "CANCELLED"
)

type User struct {
	ID           uuid.UUID `json:"id"`
	Email        string    `json:"email"`
	Name         string    `json:"name"`
	GitHubUserID string    `json:"github_user_id,omitempty"`
	AvatarURL    string    `json:"avatar_url,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type GitHubInstallation struct {
	ID             uuid.UUID `json:"id"`
	UserID         uuid.UUID `json:"user_id"`
	InstallationID int64     `json:"installation_id"`
	AccountLogin   string    `json:"account_login"`
	AccountType    string    `json:"account_type"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type Project struct {
	ID                   uuid.UUID     `json:"id"`
	UserID               uuid.UUID     `json:"user_id"`
	GitHubInstallationID *uuid.UUID    `json:"github_installation_id,omitempty"`
	Name                 string        `json:"name"`
	GitHubOwner          string        `json:"github_owner"`
	GitHubRepo           string        `json:"github_repo"`
	RepositoryURL        string        `json:"repository_url"`
	DefaultBranch        string        `json:"default_branch"`
	DefaultAgentType     string        `json:"default_agent_type"`
	Status               ProjectStatus `json:"status"`
	CreatedAt            time.Time     `json:"created_at"`
	UpdatedAt            time.Time     `json:"updated_at"`
}

type Task struct {
	ID                 uuid.UUID  `json:"id"`
	ProjectID          uuid.UUID  `json:"project_id"`
	Title              string     `json:"title"`
	Description        string     `json:"description"`
	Status             TaskStatus `json:"status"`
	TargetBranch       string     `json:"target_branch"`
	AgentType          string     `json:"agent_type"`
	AcceptanceCriteria string     `json:"acceptance_criteria,omitempty"`
	Constraints        string     `json:"constraints,omitempty"`
	Priority           string     `json:"priority,omitempty"`
	CreatedAt          time.Time  `json:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at"`
}

type AgentRun struct {
	ID                  uuid.UUID      `json:"id"`
	TaskID              uuid.UUID      `json:"task_id"`
	ProjectID           uuid.UUID      `json:"project_id"`
	Status              AgentRunStatus `json:"status"`
	GitHubOwner         string         `json:"github_owner"`
	GitHubRepo          string         `json:"github_repo"`
	RepositoryURL       string         `json:"repository_url"`
	TargetBranch        string         `json:"target_branch"`
	AgentType           string         `json:"agent_type"`
	BranchName          string         `json:"branch_name,omitempty"`
	PullRequestURL      string         `json:"pull_request_url,omitempty"`
	GitHubWorkflowRunID string         `json:"github_workflow_run_id,omitempty"`
	GitHubWorkflowURL   string         `json:"github_workflow_url,omitempty"`
	ErrorMessage        string         `json:"error_message,omitempty"`
	StartedAt           *time.Time     `json:"started_at,omitempty"`
	FinishedAt          *time.Time     `json:"finished_at,omitempty"`
	CreatedAt           time.Time      `json:"created_at"`
	UpdatedAt           time.Time      `json:"updated_at"`
}
