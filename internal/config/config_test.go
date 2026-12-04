package config

import "testing"

func TestLoadDefaults(t *testing.T) {
	t.Setenv("PORT", "")
	t.Setenv("HOST", "")
	t.Setenv("APP_ENV", "")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() unexpected error: %v", err)
	}
	if cfg.Addr() != "0.0.0.0:8080" {
		t.Fatalf("Addr() = %q, want 0.0.0.0:8080", cfg.Addr())
	}
	if cfg.ContactEmail == "" || cfg.GitHubURL == "" {
		t.Fatalf("expected non-empty default contact details")
	}
}

func TestLoadOverridesAndValidation(t *testing.T) {
	t.Setenv("HOST", "127.0.0.1")
	t.Setenv("PORT", ":9090")
	t.Setenv("APP_ENV", "production")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() unexpected error: %v", err)
	}
	if cfg.Addr() != "127.0.0.1:9090" {
		t.Fatalf("Addr() = %q, want 127.0.0.1:9090", cfg.Addr())
	}
	if cfg.IsDevelopment() {
		t.Fatalf("IsDevelopment() = true in production, want false")
	}

	t.Setenv("PORT", "99999")
	if _, err := Load(); err == nil {
		t.Fatal("expected error for out-of-range PORT, got nil")
	}
}
