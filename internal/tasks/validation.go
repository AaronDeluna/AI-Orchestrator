package tasks

import (
	"fmt"
	"strings"

	"ai-kanban/internal/model"
)

var supportedAgentTypes = map[string]struct{}{
	"claude-code": {},
}

func ValidateForAIRun(task model.Task, project model.Project) error {
	if strings.TrimSpace(task.Title) == "" {
		return fmt.Errorf("%w: title is required", model.ErrValidation)
	}
	if strings.TrimSpace(task.Description) == "" {
		return fmt.Errorf("%w: description is required", model.ErrValidation)
	}
	if strings.TrimSpace(project.RepositoryURL) == "" {
		return fmt.Errorf("%w: repository_url is required", model.ErrValidation)
	}
	if strings.TrimSpace(task.TargetBranch) == "" {
		return fmt.Errorf("%w: target_branch is required", model.ErrValidation)
	}
	if _, ok := supportedAgentTypes[task.AgentType]; !ok {
		return fmt.Errorf("%w: unsupported agent_type", model.ErrValidation)
	}
	if project.Status == model.ProjectStatusArchived {
		return fmt.Errorf("%w: archived project cannot run agent", model.ErrValidation)
	}
	return nil
}
