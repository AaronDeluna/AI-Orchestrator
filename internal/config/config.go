package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	AppEnv                  string
	AppPort                 string
	DatabaseURL             string
	JWTSecret               string
	JWTTTLMinutes           int
	GitHubAppID             int64
	GitHubAppPrivateKeyPath string
	GitHubAppWebhookSecret  string
	RunnerGitHubOwner       string
	RunnerGitHubRepo        string
	RunnerWorkflowFile      string
	RunnerWorkflowRef       string
	RunnerGitHubToken       string
	DefaultTargetBranch     string
	DefaultAgentType        string
	AllowedGitHubOwners     []string
	PublicBaseURL           string
	AgentCallbackSecret     string
}

func Load() (Config, error) {
	cfg := Config{
		AppEnv:                  envOrDefault("APP_ENV", "local"),
		AppPort:                 envOrDefault("APP_PORT", "8080"),
		DatabaseURL:             os.Getenv("DATABASE_URL"),
		JWTSecret:               os.Getenv("JWT_SECRET"),
		GitHubAppPrivateKeyPath: os.Getenv("GITHUB_APP_PRIVATE_KEY_PATH"),
		GitHubAppWebhookSecret:  os.Getenv("GITHUB_APP_WEBHOOK_SECRET"),
		RunnerGitHubOwner:       os.Getenv("RUNNER_GITHUB_OWNER"),
		RunnerGitHubRepo:        envOrDefault("RUNNER_GITHUB_REPO", "ai-kanban-runner"),
		RunnerWorkflowFile:      envOrDefault("RUNNER_WORKFLOW_FILE", "ai-agent-runner.yml"),
		RunnerWorkflowRef:       envOrDefault("RUNNER_WORKFLOW_REF", "main"),
		RunnerGitHubToken:       os.Getenv("RUNNER_GITHUB_TOKEN"),
		DefaultTargetBranch:     envOrDefault("DEFAULT_TARGET_BRANCH", "main"),
		DefaultAgentType:        envOrDefault("DEFAULT_AGENT_TYPE", "claude-code"),
		AllowedGitHubOwners:     splitCSV(os.Getenv("ALLOWED_GITHUB_OWNERS")),
		PublicBaseURL:           envOrDefault("PUBLIC_BASE_URL", "http://localhost:8080"),
		AgentCallbackSecret:     os.Getenv("AGENT_CALLBACK_SECRET"),
	}

	var err error
	cfg.JWTTTLMinutes, err = intFromEnv("JWT_TTL_MINUTES", 10080)
	if err != nil {
		return Config{}, err
	}
	cfg.GitHubAppID, err = int64FromEnv("GITHUB_APP_ID", 0)
	if err != nil {
		return Config{}, err
	}

	if cfg.DatabaseURL == "" {
		return Config{}, errors.New("DATABASE_URL is required")
	}
	if cfg.JWTSecret == "" {
		return Config{}, errors.New("JWT_SECRET is required")
	}
	if cfg.AgentCallbackSecret == "" {
		return Config{}, errors.New("AGENT_CALLBACK_SECRET is required")
	}
	if cfg.RunnerGitHubOwner == "" {
		return Config{}, errors.New("RUNNER_GITHUB_OWNER is required")
	}

	return cfg, nil
}

func (c Config) IsDev() bool {
	return c.AppEnv == "local" || c.AppEnv == "dev"
}

func envOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func splitCSV(value string) []string {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	parts := strings.Split(value, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part != "" {
			out = append(out, part)
		}
	}
	return out
}

func intFromEnv(key string, fallback int) (int, error) {
	value := os.Getenv(key)
	if value == "" {
		return fallback, nil
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("%s must be integer: %w", key, err)
	}
	return parsed, nil
}

func int64FromEnv(key string, fallback int64) (int64, error) {
	value := os.Getenv(key)
	if value == "" {
		return fallback, nil
	}
	parsed, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("%s must be integer: %w", key, err)
	}
	return parsed, nil
}
