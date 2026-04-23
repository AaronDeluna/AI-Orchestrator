package github

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"ai-kanban/internal/model"

	"github.com/golang-jwt/jwt/v5"
)

const apiBaseURL = "https://api.github.com"

type Client struct {
	httpClient     *http.Client
	appID          int64
	privateKeyPath string
	runnerToken    string
}

type Repository struct {
	Name     string `json:"name"`
	FullName string `json:"full_name"`
	HTMLURL  string `json:"html_url"`
	Private  bool   `json:"private"`
	Owner    struct {
		Login string `json:"login"`
	} `json:"owner"`
}

type DispatchInputs struct {
	TaskID        string `json:"task_id"`
	AgentRunID    string `json:"agent_run_id"`
	GitHubOwner   string `json:"github_owner"`
	GitHubRepo    string `json:"github_repo"`
	RepositoryURL string `json:"repository_url"`
	TargetBranch  string `json:"target_branch"`
	AgentType     string `json:"agent_type"`
	CallbackURL   string `json:"callback_url"`
	TaskPrompt    string `json:"task_prompt"`
}

type dispatchRequest struct {
	Ref    string         `json:"ref"`
	Inputs DispatchInputs `json:"inputs"`
}

func NewClient(httpClient *http.Client, appID int64, privateKeyPath, runnerToken string) *Client {
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 15 * time.Second}
	}
	return &Client{httpClient: httpClient, appID: appID, privateKeyPath: privateKeyPath, runnerToken: runnerToken}
}

func (c *Client) ListRepositories(ctx context.Context, installationID int64) ([]Repository, error) {
	token, err := c.createInstallationToken(ctx, installationID)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, apiBaseURL+"/installation/repositories", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/vnd.github+json")
	res, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode >= 300 {
		body, _ := io.ReadAll(io.LimitReader(res.Body, 4096))
		return nil, fmt.Errorf("github list repositories failed: %s", strings.TrimSpace(string(body)))
	}
	var payload struct {
		Repositories []Repository `json:"repositories"`
	}
	if err := json.NewDecoder(res.Body).Decode(&payload); err != nil {
		return nil, err
	}
	return payload.Repositories, nil
}

func (c *Client) DispatchWorkflow(ctx context.Context, installationID int64, runnerOwner, runnerRepo, workflowFile, ref string, inputs DispatchInputs) error {
	token := c.runnerToken
	if token == "" {
		var err error
		token, err = c.createInstallationToken(ctx, installationID)
		if err != nil {
			return err
		}
	}

	body, err := json.Marshal(dispatchRequest{Ref: ref, Inputs: inputs})
	if err != nil {
		return err
	}
	url := fmt.Sprintf("%s/repos/%s/%s/actions/workflows/%s/dispatches", apiBaseURL, runnerOwner, runnerRepo, workflowFile)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("Content-Type", "application/json")

	res, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusNoContent {
		payload, _ := io.ReadAll(io.LimitReader(res.Body, 4096))
		return fmt.Errorf("github workflow dispatch failed: status=%d body=%s", res.StatusCode, strings.TrimSpace(string(payload)))
	}
	return nil
}

func (c *Client) createInstallationToken(ctx context.Context, installationID int64) (string, error) {
	if installationID == 0 {
		return "", fmt.Errorf("%w: installation_id is required", model.ErrValidation)
	}
	if c.appID == 0 || c.privateKeyPath == "" {
		return "", fmt.Errorf("github app credentials are not configured")
	}
	appJWT, err := c.createAppJWT()
	if err != nil {
		return "", err
	}
	url := fmt.Sprintf("%s/app/installations/%d/access_tokens", apiBaseURL, installationID)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader([]byte("{}")))
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+appJWT)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("Content-Type", "application/json")

	res, err := c.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()
	if res.StatusCode >= 300 {
		body, _ := io.ReadAll(io.LimitReader(res.Body, 4096))
		return "", fmt.Errorf("github installation token failed: %s", strings.TrimSpace(string(body)))
	}
	var payload struct {
		Token string `json:"token"`
	}
	if err := json.NewDecoder(res.Body).Decode(&payload); err != nil {
		return "", err
	}
	return payload.Token, nil
}

func (c *Client) createAppJWT() (string, error) {
	privateKeyBytes, err := os.ReadFile(c.privateKeyPath)
	if err != nil {
		return "", err
	}
	block, _ := pem.Decode(privateKeyBytes)
	if block == nil {
		return "", fmt.Errorf("invalid github app private key")
	}
	parsedKey, err := x509.ParsePKCS1PrivateKey(block.Bytes)
	if err != nil {
		pkcs8Key, pkcs8Err := x509.ParsePKCS8PrivateKey(block.Bytes)
		if pkcs8Err != nil {
			return "", err
		}
		rsaKey, ok := pkcs8Key.(*rsa.PrivateKey)
		if !ok {
			return "", fmt.Errorf("github app private key must be RSA")
		}
		parsedKey = rsaKey
	}

	now := time.Now()
	claims := jwt.RegisteredClaims{
		IssuedAt:  jwt.NewNumericDate(now.Add(-time.Minute)),
		ExpiresAt: jwt.NewNumericDate(now.Add(9 * time.Minute)),
		Issuer:    fmt.Sprintf("%d", c.appID),
		ID:        randomJWTID(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	return token.SignedString(parsedKey)
}

func randomJWTID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	return fmt.Sprintf("%x", b[:])
}
