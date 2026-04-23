package prompt

import (
	"fmt"

	"ai-kanban/internal/model"
)

func BuildTaskPrompt(task model.Task, run model.AgentRun) string {
	return fmt.Sprintf(`You are an autonomous AI coding agent.

Goal:
Implement the task and create a GitHub Pull Request.

Task ID:
%s

Agent Run ID:
%s

Repository:
%s

Target branch:
%s

Task title:
%s

Task description:
%s

Acceptance criteria:
%s

Constraints:
%s

Rules:
- Clone the target repository.
- Create a new branch from the target branch.
- Branch name must include the task ID.
- Make the smallest safe code change.
- Do not change unrelated files.
- Do not modify secrets.
- Do not modify CI/CD configuration unless explicitly requested.
- Do not merge anything.
- Open a Pull Request against the target branch.
- Pull Request title must include the task title.
- Pull Request body must include task ID and agent run ID.
- Run relevant tests before creating the PR.
- If the task is unclear, do not invent requirements. Create a failure callback with a clear error message.

Expected result:
A GitHub Pull Request for this task.`, task.ID, run.ID, run.RepositoryURL, run.TargetBranch, task.Title, task.Description, safeBlock(task.AcceptanceCriteria), safeBlock(task.Constraints))
}

func safeBlock(value string) string {
	if value == "" {
		return "N/A"
	}
	return value
}
