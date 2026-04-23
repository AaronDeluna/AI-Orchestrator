package prompt

import (
	"strings"
	"testing"

	"ai-kanban/internal/model"

	"github.com/google/uuid"
)

func TestBuildTaskPrompt(t *testing.T) {
	task := model.Task{
		ID:                 uuid.MustParse("11111111-1111-1111-1111-111111111111"),
		Title:              "Add email validation",
		Description:        "Reject malformed emails",
		TargetBranch:       "main",
		AcceptanceCriteria: "- invalid email returns 400",
		Constraints:        "- do not change schema",
	}
	run := model.AgentRun{
		ID:            uuid.MustParse("22222222-2222-2222-2222-222222222222"),
		RepositoryURL: "https://github.com/acme/backend",
		TargetBranch:  "main",
	}

	out := BuildTaskPrompt(task, run)
	required := []string{
		"You are an autonomous AI coding agent.",
		task.ID.String(),
		run.ID.String(),
		run.RepositoryURL,
		task.Title,
		task.Description,
		task.AcceptanceCriteria,
		task.Constraints,
		"Pull Request body must include task ID and agent run ID.",
	}
	for _, item := range required {
		if !strings.Contains(out, item) {
			t.Fatalf("prompt does not contain %q", item)
		}
	}
}
