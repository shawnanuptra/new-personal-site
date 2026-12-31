package config

import (
	"os"
	"testing"
)

func TestLoad_Defaults(t *testing.T) {
	t.Setenv("APP_ENV", "test")
	t.Setenv("HTTP_ADDR", "")
	t.Setenv("CONTENT_BLOGS_DIR", "")
	t.Setenv("CONTENT_PROJECTS_DIR", "")
	// avoid loading a real .env.test file influencing values unexpectedly
	_ = os.Unsetenv("APP_ENV")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.HTTPAddr != ":8080" {
		t.Fatalf("HTTPAddr = %q", cfg.HTTPAddr)
	}
	if cfg.BlogsDir == "" || cfg.ProjectsDir == "" {
		t.Fatalf("expected default content dirs, got blogs=%q projects=%q", cfg.BlogsDir, cfg.ProjectsDir)
	}
}
