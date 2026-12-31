package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	Env            string
	HTTPAddr       string
	BlogsDir       string
	ProjectsDir    string
	EntriesDir     string
	RequestTimeout time.Duration
}

func Load() (Config, error) {
	env := os.Getenv("APP_ENV")
	if env == "" {
		env = "local"
	}

	// Load .env.<env> when present. Missing file is not fatal if required env vars are already set.
	if err := godotenv.Load(fmt.Sprintf(".env.%s", env)); err != nil && !os.IsNotExist(err) {
		return Config{}, fmt.Errorf("load .env.%s: %w", env, err)
	}

	cfg := Config{
		Env:            env,
		HTTPAddr:       getenvDefault("HTTP_ADDR", ":8080"),
		BlogsDir:       getenvDefault("CONTENT_BLOGS_DIR", filepath.Join("content", "blogs")),
		ProjectsDir:    getenvDefault("CONTENT_PROJECTS_DIR", filepath.Join("content", "projects")),
		EntriesDir:     getenvDefault("CONTENT_TODAY_I_LEARNED_DIR", filepath.Join("content", "today-i-learned")),
		RequestTimeout: 10 * time.Second,
	}

	if strings.TrimSpace(cfg.BlogsDir) == "" {
		return Config{}, fmt.Errorf("CONTENT_BLOGS_DIR is required")
	}
	if strings.TrimSpace(cfg.ProjectsDir) == "" {
		return Config{}, fmt.Errorf("CONTENT_PROJECTS_DIR is required")
	}
	if strings.TrimSpace(cfg.EntriesDir) == "" {
		return Config{}, fmt.Errorf("CONTENT_TODAY_I_LEARNED_DIR is required")
	}

	return cfg, nil
}

func getenvDefault(key, fallback string) string {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback
	}
	return v
}
