package http

import (
	stdhttp "net/http"

	"ai-kanban/internal/auth"
	"ai-kanban/internal/http/handlers"
	"ai-kanban/internal/http/middleware"
)

type RouterDeps struct {
	JWTManager         *auth.JWTManager
	HealthHandler      *handlers.HealthHandler
	AuthHandler        *handlers.AuthHandler
	GitHubHandler      *handlers.GitHubHandler
	ProjectHandler     *handlers.ProjectHandler
	TaskHandler        *handlers.TaskHandler
	AgentRunHandler    *handlers.AgentRunHandler
	CallbackHandler    *handlers.CallbackHandler
	LoggingMiddleware  func(stdhttp.Handler) stdhttp.Handler
	RecoveryMiddleware func(stdhttp.Handler) stdhttp.Handler
}

func NewRouter(deps RouterDeps) stdhttp.Handler {
	mux := stdhttp.NewServeMux()
	mux.HandleFunc("GET /health", deps.HealthHandler.Handle)
	mux.HandleFunc("POST /auth/dev-login", deps.AuthHandler.DevLogin)

	protected := stdhttp.NewServeMux()
	protected.HandleFunc("POST /github/installations", deps.GitHubHandler.CreateInstallation)
	protected.HandleFunc("GET /github/repositories", deps.GitHubHandler.ListRepositories)
	protected.HandleFunc("POST /projects", deps.ProjectHandler.Create)
	protected.HandleFunc("GET /projects", deps.ProjectHandler.List)
	protected.HandleFunc("GET /projects/{project_id}", deps.ProjectHandler.Get)
	protected.HandleFunc("POST /projects/{project_id}/tasks", deps.TaskHandler.Create)
	protected.HandleFunc("GET /projects/{project_id}/tasks", deps.TaskHandler.ListByProject)
	protected.HandleFunc("GET /tasks/{task_id}", deps.TaskHandler.Get)
	protected.HandleFunc("PATCH /tasks/{task_id}", deps.TaskHandler.Update)
	protected.HandleFunc("PATCH /tasks/{task_id}/status", deps.TaskHandler.UpdateStatus)
	protected.HandleFunc("GET /tasks/{task_id}/agent-runs", deps.AgentRunHandler.ListByTask)
	protected.HandleFunc("GET /agent-runs/{agent_run_id}", deps.AgentRunHandler.Get)

	authenticated := middleware.Chain(protected, middleware.Auth(deps.JWTManager))
	mux.Handle("/", authenticated)
	mux.HandleFunc("POST /callbacks/github-actions/agent-run", deps.CallbackHandler.Handle)

	return middleware.Chain(mux, deps.RecoveryMiddleware, middleware.RequestIDMiddleware(), deps.LoggingMiddleware)
}
