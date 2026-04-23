package tasks

import (
	"testing"

	"ai-kanban/internal/model"
)

func TestValidateForAIRun(t *testing.T) {
	validTask := model.Task{
		Title:        "Add validation",
		Description:  "Implement validation",
		TargetBranch: "main",
		AgentType:    "claude-code",
	}
	validProject := model.Project{
		RepositoryURL: "https://github.com/acme/repo",
		Status:        model.ProjectStatusActive,
	}

	if err := ValidateForAIRun(validTask, validProject); err != nil {
		t.Fatalf("ValidateForAIRun() unexpected error: %v", err)
	}

	invalidTask := validTask
	invalidTask.Description = ""
	if err := ValidateForAIRun(invalidTask, validProject); err == nil {
		t.Fatal("expected validation error for empty description")
	}

	archivedProject := validProject
	archivedProject.Status = model.ProjectStatusArchived
	if err := ValidateForAIRun(validTask, archivedProject); err == nil {
		t.Fatal("expected validation error for archived project")
	}
}
