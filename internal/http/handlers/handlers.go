package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"ai-kanban/internal/auth"
	ghclient "ai-kanban/internal/github"
	"ai-kanban/internal/http/dto"
	"ai-kanban/internal/http/middleware"
	"ai-kanban/internal/model"
	"ai-kanban/internal/orchestrator"
	"ai-kanban/internal/projects"
	tasksvc "ai-kanban/internal/tasks"

	"github.com/google/uuid"
)

type UserStore interface {
	UpsertDevUser(ctx context.Context, email, name string) (model.User, error)
	GetByID(ctx context.Context, id uuid.UUID) (model.User, error)
}

type InstallationStore interface {
	CreateInstallation(ctx context.Context, installation model.GitHubInstallation) (model.GitHubInstallation, error)
	ListInstallationsByUserID(ctx context.Context, userID uuid.UUID) ([]model.GitHubInstallation, error)
	GetInstallationByID(ctx context.Context, id uuid.UUID) (model.GitHubInstallation, error)
}

type ProjectStore interface {
	GetProjectByID(ctx context.Context, id uuid.UUID) (model.Project, error)
}

type TaskStore interface {
	GetTaskByID(ctx context.Context, id uuid.UUID) (model.Task, error)
}

type AgentRunStore interface {
	ListAgentRunsByTaskID(ctx context.Context, taskID uuid.UUID) ([]model.AgentRun, error)
	GetAgentRunByID(ctx context.Context, id uuid.UUID) (model.AgentRun, error)
}

type HealthHandler struct{}

func (h *HealthHandler) Handle(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

type AuthHandler struct {
	Users      UserStore
	JWTManager *auth.JWTManager
	IsDev      bool
}

func (h *AuthHandler) DevLogin(w http.ResponseWriter, r *http.Request) {
	if !h.IsDev {
		writeError(w, fmt.Errorf("%w: dev-login is disabled", model.ErrForbidden))
		return
	}
	var req dto.DevLoginRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, fmt.Errorf("%w: invalid json", model.ErrValidation))
		return
	}
	if strings.TrimSpace(req.Email) == "" {
		writeError(w, fmt.Errorf("%w: email is required", model.ErrValidation))
		return
	}
	user, err := h.Users.UpsertDevUser(r.Context(), req.Email, req.Name)
	if err != nil {
		writeError(w, err)
		return
	}
	token, err := h.JWTManager.Generate(user)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, dto.DevLoginResponse{AccessToken: token, User: user})
}

type GitHubHandler struct {
	Installations InstallationStore
	Client        *ghclient.Client
}

func (h *GitHubHandler) CreateInstallation(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserID(r.Context())
	if !ok {
		writeError(w, fmt.Errorf("%w: user id missing", model.ErrUnauthorized))
		return
	}
	var req dto.CreateInstallationRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, fmt.Errorf("%w: invalid json", model.ErrValidation))
		return
	}
	if req.InstallationID == 0 {
		writeError(w, fmt.Errorf("%w: installation_id is required", model.ErrValidation))
		return
	}
	if strings.TrimSpace(req.AccountLogin) == "" {
		writeError(w, fmt.Errorf("%w: account_login is required", model.ErrValidation))
		return
	}
	now := time.Now().UTC()
	installation, err := h.Installations.CreateInstallation(r.Context(), model.GitHubInstallation{
		ID:             uuid.New(),
		UserID:         userID,
		InstallationID: req.InstallationID,
		AccountLogin:   req.AccountLogin,
		AccountType:    req.AccountType,
		CreatedAt:      now,
		UpdatedAt:      now,
	})
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, dto.DataResponse{Data: installation})
}

func (h *GitHubHandler) ListRepositories(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserID(r.Context())
	if !ok {
		writeError(w, fmt.Errorf("%w: user id missing", model.ErrUnauthorized))
		return
	}
	installations, err := h.Installations.ListInstallationsByUserID(r.Context(), userID)
	if err != nil {
		writeError(w, err)
		return
	}
	type repositoryResult struct {
		InstallationID int64                 `json:"installation_id"`
		Repositories   []ghclient.Repository `json:"repositories"`
	}
	results := make([]repositoryResult, 0, len(installations))
	for _, installation := range installations {
		repos, err := h.Client.ListRepositories(r.Context(), installation.InstallationID)
		if err != nil {
			writeError(w, err)
			return
		}
		results = append(results, repositoryResult{InstallationID: installation.InstallationID, Repositories: repos})
	}
	writeJSON(w, http.StatusOK, dto.DataResponse{Data: results})
}

type ProjectHandler struct {
	Service *projects.Service
}

func (h *ProjectHandler) Create(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserID(r.Context())
	if !ok {
		writeError(w, fmt.Errorf("%w: user id missing", model.ErrUnauthorized))
		return
	}
	var req dto.CreateProjectRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, fmt.Errorf("%w: invalid json", model.ErrValidation))
		return
	}
	var installationID *uuid.UUID
	if req.GitHubInstallationID != nil && strings.TrimSpace(*req.GitHubInstallationID) != "" {
		parsed, err := uuid.Parse(*req.GitHubInstallationID)
		if err != nil {
			writeError(w, fmt.Errorf("%w: github_installation_id is invalid", model.ErrValidation))
			return
		}
		installationID = &parsed
	}
	project, err := h.Service.Create(r.Context(), userID, projects.CreateInput{
		Name:                 req.Name,
		GitHubInstallationID: installationID,
		GitHubOwner:          req.GitHubOwner,
		GitHubRepo:           req.GitHubRepo,
		RepositoryURL:        req.RepositoryURL,
		DefaultBranch:        req.DefaultBranch,
		DefaultAgentType:     req.DefaultAgentType,
	})
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, dto.DataResponse{Data: project})
}

func (h *ProjectHandler) List(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserID(r.Context())
	if !ok {
		writeError(w, fmt.Errorf("%w: user id missing", model.ErrUnauthorized))
		return
	}
	items, err := h.Service.List(r.Context(), userID)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, dto.DataResponse{Data: items})
}

func (h *ProjectHandler) Get(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserID(r.Context())
	if !ok {
		writeError(w, fmt.Errorf("%w: user id missing", model.ErrUnauthorized))
		return
	}
	projectID, err := uuid.Parse(r.PathValue("project_id"))
	if err != nil {
		writeError(w, fmt.Errorf("%w: invalid project_id", model.ErrValidation))
		return
	}
	project, err := h.Service.GetOwned(r.Context(), userID, projectID)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, dto.DataResponse{Data: project})
}

type TaskHandler struct {
	Projects     *projects.Service
	Tasks        *tasksvc.Service
	Orchestrator *orchestrator.Service
}

func (h *TaskHandler) Create(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserID(r.Context())
	if !ok {
		writeError(w, fmt.Errorf("%w: user id missing", model.ErrUnauthorized))
		return
	}
	projectID, err := uuid.Parse(r.PathValue("project_id"))
	if err != nil {
		writeError(w, fmt.Errorf("%w: invalid project_id", model.ErrValidation))
		return
	}
	project, err := h.Projects.GetOwned(r.Context(), userID, projectID)
	if err != nil {
		writeError(w, err)
		return
	}
	var req dto.CreateTaskRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, fmt.Errorf("%w: invalid json", model.ErrValidation))
		return
	}
	task, err := h.Tasks.Create(r.Context(), project, tasksvc.CreateInput{
		ProjectID:          projectID,
		Title:              req.Title,
		Description:        req.Description,
		TargetBranch:       req.TargetBranch,
		AgentType:          req.AgentType,
		AcceptanceCriteria: req.AcceptanceCriteria,
		Constraints:        req.Constraints,
		Priority:           req.Priority,
	})
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, dto.DataResponse{Data: task})
}

func (h *TaskHandler) ListByProject(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserID(r.Context())
	if !ok {
		writeError(w, fmt.Errorf("%w: user id missing", model.ErrUnauthorized))
		return
	}
	projectID, err := uuid.Parse(r.PathValue("project_id"))
	if err != nil {
		writeError(w, fmt.Errorf("%w: invalid project_id", model.ErrValidation))
		return
	}
	if _, err := h.Projects.GetOwned(r.Context(), userID, projectID); err != nil {
		writeError(w, err)
		return
	}
	items, err := h.Tasks.ListByProject(r.Context(), projectID)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, dto.DataResponse{Data: items})
}

func (h *TaskHandler) Get(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserID(r.Context())
	if !ok {
		writeError(w, fmt.Errorf("%w: user id missing", model.ErrUnauthorized))
		return
	}
	task, project, err := h.loadOwnedTask(r.Context(), userID, r.PathValue("task_id"))
	if err != nil {
		writeError(w, err)
		return
	}
	_ = project
	writeJSON(w, http.StatusOK, dto.DataResponse{Data: task})
}

func (h *TaskHandler) Update(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserID(r.Context())
	if !ok {
		writeError(w, fmt.Errorf("%w: user id missing", model.ErrUnauthorized))
		return
	}
	task, _, err := h.loadOwnedTask(r.Context(), userID, r.PathValue("task_id"))
	if err != nil {
		writeError(w, err)
		return
	}
	var req dto.UpdateTaskRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, fmt.Errorf("%w: invalid json", model.ErrValidation))
		return
	}
	updated, err := h.Tasks.Update(r.Context(), task, tasksvc.UpdateInput{
		Title:              req.Title,
		Description:        req.Description,
		TargetBranch:       req.TargetBranch,
		AgentType:          req.AgentType,
		AcceptanceCriteria: req.AcceptanceCriteria,
		Constraints:        req.Constraints,
		Priority:           req.Priority,
	})
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, dto.DataResponse{Data: updated})
}

func (h *TaskHandler) UpdateStatus(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserID(r.Context())
	if !ok {
		writeError(w, fmt.Errorf("%w: user id missing", model.ErrUnauthorized))
		return
	}
	task, _, err := h.loadOwnedTask(r.Context(), userID, r.PathValue("task_id"))
	if err != nil {
		writeError(w, err)
		return
	}
	var req dto.UpdateTaskStatusRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, fmt.Errorf("%w: invalid json", model.ErrValidation))
		return
	}
	newStatus := model.TaskStatus(req.Status)
	if newStatus == model.TaskStatusReadyForAI {
		result, err := h.Orchestrator.StartForTask(r.Context(), task.ID)
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, dto.DataResponse{Data: result})
		return
	}
	updated, err := h.Tasks.UpdateStatus(r.Context(), task, newStatus)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, dto.DataResponse{Data: updated})
}

func (h *TaskHandler) loadOwnedTask(ctx context.Context, userID uuid.UUID, taskIDValue string) (model.Task, model.Project, error) {
	taskID, err := uuid.Parse(taskIDValue)
	if err != nil {
		return model.Task{}, model.Project{}, fmt.Errorf("%w: invalid task_id", model.ErrValidation)
	}
	task, err := h.Tasks.Get(ctx, taskID)
	if err != nil {
		return model.Task{}, model.Project{}, err
	}
	project, err := h.Projects.GetOwned(ctx, userID, task.ProjectID)
	if err != nil {
		return model.Task{}, model.Project{}, err
	}
	return task, project, nil
}

type AgentRunHandler struct {
	Projects  *projects.Service
	Tasks     *tasksvc.Service
	AgentRuns AgentRunStore
}

func (h *AgentRunHandler) ListByTask(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserID(r.Context())
	if !ok {
		writeError(w, fmt.Errorf("%w: user id missing", model.ErrUnauthorized))
		return
	}
	taskID, err := uuid.Parse(r.PathValue("task_id"))
	if err != nil {
		writeError(w, fmt.Errorf("%w: invalid task_id", model.ErrValidation))
		return
	}
	task, err := h.Tasks.Get(r.Context(), taskID)
	if err != nil {
		writeError(w, err)
		return
	}
	if _, err := h.Projects.GetOwned(r.Context(), userID, task.ProjectID); err != nil {
		writeError(w, err)
		return
	}
	items, err := h.AgentRuns.ListAgentRunsByTaskID(r.Context(), taskID)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, dto.DataResponse{Data: items})
}

func (h *AgentRunHandler) Get(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserID(r.Context())
	if !ok {
		writeError(w, fmt.Errorf("%w: user id missing", model.ErrUnauthorized))
		return
	}
	agentRunID, err := uuid.Parse(r.PathValue("agent_run_id"))
	if err != nil {
		writeError(w, fmt.Errorf("%w: invalid agent_run_id", model.ErrValidation))
		return
	}
	run, err := h.AgentRuns.GetAgentRunByID(r.Context(), agentRunID)
	if err != nil {
		writeError(w, err)
		return
	}
	task, err := h.Tasks.Get(r.Context(), run.TaskID)
	if err != nil {
		writeError(w, err)
		return
	}
	if _, err := h.Projects.GetOwned(r.Context(), userID, task.ProjectID); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, dto.DataResponse{Data: run})
}

type CallbackHandler struct {
	Secret       string
	Orchestrator *orchestrator.Service
}

func (h *CallbackHandler) Handle(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("X-Agent-Callback-Secret") != h.Secret {
		writeError(w, fmt.Errorf("%w: invalid callback secret", model.ErrUnauthorized))
		return
	}
	var req orchestrator.CallbackPayload
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, fmt.Errorf("%w: invalid json", model.ErrValidation))
		return
	}
	result, err := h.Orchestrator.HandleCallback(r.Context(), req)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, dto.DataResponse{Data: result})
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func decodeJSON(r *http.Request, dest any) error {
	return json.NewDecoder(r.Body).Decode(dest)
}

func writeError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	code := "INTERNAL_ERROR"
	message := "internal server error"

	switch {
	case errors.Is(err, model.ErrValidation), errors.Is(err, model.ErrInvalidStatus):
		status = http.StatusBadRequest
		code = "VALIDATION_ERROR"
		message = lastErrorMessage(err)
	case errors.Is(err, model.ErrUnauthorized):
		status = http.StatusUnauthorized
		code = "UNAUTHORIZED"
		message = lastErrorMessage(err)
	case errors.Is(err, model.ErrForbidden):
		status = http.StatusForbidden
		code = "FORBIDDEN"
		message = lastErrorMessage(err)
	case errors.Is(err, model.ErrNotFound):
		status = http.StatusNotFound
		code = "NOT_FOUND"
		message = lastErrorMessage(err)
	case errors.Is(err, model.ErrConflict):
		status = http.StatusConflict
		code = "CONFLICT"
		message = lastErrorMessage(err)
	}

	writeJSON(w, status, dto.ErrorResponse{
		Error: dto.ErrorBody{
			Code:    code,
			Message: message,
		},
	})
}

func lastErrorMessage(err error) string {
	parts := strings.Split(err.Error(), ": ")
	return parts[len(parts)-1]
}
