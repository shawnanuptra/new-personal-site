package config

import (
	"fmt"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	Env              string
	HTTPAddr         string
	SanityProjectID  string
	SanityAPIVersion string
	SanityDataset    string
	RequestTimeout   time.Duration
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
		Env:              env,
		HTTPAddr:         getenvDefault("HTTP_ADDR", ":8080"),
		SanityProjectID:  strings.TrimSpace(os.Getenv("SANITY_PROJECT_ID")),
		SanityAPIVersion: strings.TrimSpace(os.Getenv("SANITY_API_VERSION")),
		SanityDataset:    getenvDefault("SANITY_DATASET", "production"),
		RequestTimeout:   10 * time.Second,
	}

	if cfg.SanityProjectID == "" {
		return Config{}, fmt.Errorf("SANITY_PROJECT_ID is required")
	}
	if cfg.SanityAPIVersion == "" {
		return Config{}, fmt.Errorf("SANITY_API_VERSION is required")
	}
	if cfg.SanityDataset == "" {
		return Config{}, fmt.Errorf("SANITY_DATASET is required")
	}
	if _, err := cfg.SanityQueryURL(); err != nil {
		return Config{}, err
	}

	return cfg, nil
}

func (c Config) SanityQueryURL() (string, error) {
	projectID := strings.TrimSpace(c.SanityProjectID)
	apiVersion := strings.TrimSpace(c.SanityAPIVersion)
	dataset := strings.TrimSpace(c.SanityDataset)

	if projectID == "" || apiVersion == "" || dataset == "" {
		return "", fmt.Errorf("sanity config is incomplete")
	}

	// Allow API version with or without leading "v" in config, but preserve as provided.
	u := &url.URL{
		Scheme: "https",
		Host:   fmt.Sprintf("%s.api.sanity.io", projectID),
		Path:   fmt.Sprintf("/%s/data/query/%s", apiVersion, dataset),
	}
	return u.String(), nil
}

func getenvDefault(key, fallback string) string {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback
	}
	return v
}
