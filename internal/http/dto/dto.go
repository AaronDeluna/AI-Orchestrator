package dto

type ErrorResponse struct {
	Error ErrorBody `json:"error"`
}

type ErrorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type DataResponse struct {
	Data any `json:"data"`
}

type DevLoginRequest struct {
	Email string `json:"email"`
	Name  string `json:"name"`
}

type DevLoginResponse struct {
	AccessToken string `json:"access_token"`
	User        any    `json:"user"`
}

type CreateInstallationRequest struct {
	InstallationID int64  `json:"installation_id"`
	AccountLogin   string `json:"account_login"`
	AccountType    string `json:"account_type"`
}

type CreateProjectRequest struct {
	Name                 string  `json:"name"`
	GitHubInstallationID *string `json:"github_installation_id"`
	GitHubOwner          string  `json:"github_owner"`
	GitHubRepo           string  `json:"github_repo"`
	RepositoryURL        string  `json:"repository_url"`
	DefaultBranch        string  `json:"default_branch"`
	DefaultAgentType     string  `json:"default_agent_type"`
}

type CreateTaskRequest struct {
	Title              string `json:"title"`
	Description        string `json:"description"`
	TargetBranch       string `json:"target_branch"`
	AgentType          string `json:"agent_type"`
	AcceptanceCriteria string `json:"acceptance_criteria"`
	Constraints        string `json:"constraints"`
	Priority           string `json:"priority"`
}

type UpdateTaskRequest struct {
	Title              *string `json:"title"`
	Description        *string `json:"description"`
	TargetBranch       *string `json:"target_branch"`
	AgentType          *string `json:"agent_type"`
	AcceptanceCriteria *string `json:"acceptance_criteria"`
	Constraints        *string `json:"constraints"`
	Priority           *string `json:"priority"`
}

type UpdateTaskStatusRequest struct {
	Status string `json:"status"`
}
