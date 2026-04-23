package handlers

import (
	"bytes"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"ai-kanban/internal/model"
	"ai-kanban/internal/orchestrator"
)

func TestCallbackSecretValidation(t *testing.T) {
	handler := &CallbackHandler{
		Secret:       "expected-secret",
		Orchestrator: nil,
	}

	req := httptest.NewRequest(http.MethodPost, "/callbacks/github-actions/agent-run", bytes.NewBufferString(`{}`))
	req.Header.Set("X-Agent-Callback-Secret", "wrong-secret")
	rec := httptest.NewRecorder()

	handler.Handle(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
	body, _ := io.ReadAll(rec.Body)
	if !bytes.Contains(body, []byte(`"code":"UNAUTHORIZED"`)) {
		t.Fatalf("unexpected body: %s", string(body))
	}
}

func TestCallbackSuccessHandling(t *testing.T) {
	service, tasksStore, agentRunsStore := newTestOrchestratorService()
	handler := &CallbackHandler{Secret: "secret", Orchestrator: service}

	reqBody := `{"agent_run_id":"22222222-2222-2222-2222-222222222222","status":"PR_CREATED","branch_name":"ai/task","pull_request_url":"https://github.com/acme/repo/pull/1","github_workflow_run_id":"123","github_workflow_url":"https://github.com/org/runner/actions/runs/123"}`
	req := httptest.NewRequest(http.MethodPost, "/callbacks/github-actions/agent-run", bytes.NewBufferString(reqBody))
	req.Header.Set("X-Agent-Callback-Secret", "secret")
	rec := httptest.NewRecorder()

	handler.Handle(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if agentRunsStore.run.Status != model.AgentRunStatusPRCreated {
		t.Fatalf("agent run status = %s", agentRunsStore.run.Status)
	}
	if tasksStore.task.Status != model.TaskStatusPRCreated {
		t.Fatalf("task status = %s", tasksStore.task.Status)
	}
}

func TestCallbackFailureHandling(t *testing.T) {
	service, tasksStore, agentRunsStore := newTestOrchestratorService()
	handler := &CallbackHandler{Secret: "secret", Orchestrator: service}

	reqBody := `{"agent_run_id":"22222222-2222-2222-2222-222222222222","status":"FAILED","error_message":"Tests failed"}`
	req := httptest.NewRequest(http.MethodPost, "/callbacks/github-actions/agent-run", bytes.NewBufferString(reqBody))
	req.Header.Set("X-Agent-Callback-Secret", "secret")
	rec := httptest.NewRecorder()

	handler.Handle(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if agentRunsStore.run.Status != model.AgentRunStatusFailed {
		t.Fatalf("agent run status = %s", agentRunsStore.run.Status)
	}
	if tasksStore.task.Status != model.TaskStatusFailed {
		t.Fatalf("task status = %s", tasksStore.task.Status)
	}
	if agentRunsStore.run.ErrorMessage != "Tests failed" {
		t.Fatalf("error_message = %q", agentRunsStore.run.ErrorMessage)
	}
}

func newTestOrchestratorService() (*orchestrator.Service, *taskStoreMock, *agentRunStoreMock) {
	taskStore := &taskStoreMock{
		task: model.Task{
			ID:        mustUUID("11111111-1111-1111-1111-111111111111"),
			ProjectID: mustUUID("33333333-3333-3333-3333-333333333333"),
			Status:    model.TaskStatusAIWorking,
		},
	}
	agentRunStore := &agentRunStoreMock{
		run: model.AgentRun{
			ID:        mustUUID("22222222-2222-2222-2222-222222222222"),
			TaskID:    taskStore.task.ID,
			ProjectID: taskStore.task.ProjectID,
			Status:    model.AgentRunStatusDispatched,
		},
	}
	service := orchestrator.NewService(
		txManagerMock{},
		taskStore,
		projectStoreMock{},
		agentRunStore,
		nil,
		nil,
		slog.New(slog.NewTextHandler(io.Discard, nil)),
		orchestrator.Config{},
	)
	return service, taskStore, agentRunStore
}
