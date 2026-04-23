package projects

import (
	"fmt"
	"net/url"
	"strings"

	"ai-kanban/internal/model"
)

func ValidateRepositoryURL(value string) error {
	parsed, err := url.Parse(value)
	if err != nil {
		return fmt.Errorf("%w: repository_url is invalid", model.ErrValidation)
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return fmt.Errorf("%w: repository_url must use http or https", model.ErrValidation)
	}
	if !strings.EqualFold(parsed.Host, "github.com") {
		return fmt.Errorf("%w: repository_url must be github.com URL", model.ErrValidation)
	}
	if strings.Trim(parsed.Path, "/") == "" {
		return fmt.Errorf("%w: repository_url path is required", model.ErrValidation)
	}
	return nil
}

func ValidateAllowedOwner(owner string, allowed []string) error {
	if strings.TrimSpace(owner) == "" {
		return fmt.Errorf("%w: github_owner is required", model.ErrValidation)
	}
	if len(allowed) == 0 {
		return nil
	}
	for _, allowedOwner := range allowed {
		if strings.EqualFold(strings.TrimSpace(allowedOwner), owner) {
			return nil
		}
	}
	return fmt.Errorf("%w: github_owner is not allowed", model.ErrValidation)
}
