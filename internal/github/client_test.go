package github

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestDispatchWorkflowRequestBody(t *testing.T) {
	var capturedBody []byte
	var capturedAuth string
	client := NewClient(&http.Client{
		Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			capturedAuth = req.Header.Get("Authorization")
			body, _ := io.ReadAll(req.Body)
			capturedBody = body
			return &http.Response{
				StatusCode: http.StatusNoContent,
				Body:       io.NopCloser(bytes.NewBuffer(nil)),
				Header:     make(http.Header),
			}, nil
		}),
	}, 0, "", "runner-token")

	err := client.DispatchWorkflow(context.Background(), 123, "runner-org", "runner-repo", "workflow.yml", "main", DispatchInputs{
		TaskID:        "task-1",
		AgentRunID:    "run-1",
		GitHubOwner:   "acme",
		GitHubRepo:    "backend",
		RepositoryURL: "https://github.com/acme/backend",
		TargetBranch:  "main",
		AgentType:     "claude-code",
		CallbackURL:   "https://service/callbacks/github-actions/agent-run",
		TaskPrompt:    "prompt text",
	})
	if err != nil {
		t.Fatalf("DispatchWorkflow() error = %v", err)
	}
	if capturedAuth != "Bearer runner-token" {
		t.Fatalf("expected runner token auth header, got %q", capturedAuth)
	}
	body := string(capturedBody)
	required := []string{
		`"ref":"main"`,
		`"task_id":"task-1"`,
		`"agent_run_id":"run-1"`,
		`"github_owner":"acme"`,
		`"repository_url":"https://github.com/acme/backend"`,
		`"task_prompt":"prompt text"`,
	}
	for _, item := range required {
		if !strings.Contains(body, item) {
			t.Fatalf("dispatch body does not contain %q. body=%s", item, body)
		}
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}
