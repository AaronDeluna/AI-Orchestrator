package github

import (
	"context"

	"ai-kanban/internal/model"
)

type InstallationStore interface {
	CreateInstallation(ctx context.Context, installation model.GitHubInstallation) (model.GitHubInstallation, error)
	ListInstallationsByUserID(ctx context.Context, userID string) ([]model.GitHubInstallation, error)
}
