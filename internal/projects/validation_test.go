package projects

import "testing"

func TestValidateRepositoryURL(t *testing.T) {
	if err := ValidateRepositoryURL("https://github.com/acme/repo"); err != nil {
		t.Fatalf("expected valid url, got %v", err)
	}
	if err := ValidateRepositoryURL("https://gitlab.com/acme/repo"); err == nil {
		t.Fatal("expected error for non-github host")
	}
}

func TestValidateAllowedOwner(t *testing.T) {
	if err := ValidateAllowedOwner("acme", []string{"acme", "other"}); err != nil {
		t.Fatalf("expected allowed owner, got %v", err)
	}
	if err := ValidateAllowedOwner("blocked", []string{"acme"}); err == nil {
		t.Fatal("expected blocked owner error")
	}
}
