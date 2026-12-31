package config

import "testing"

func TestSanityQueryURL(t *testing.T) {
	cfg := Config{
		SanityProjectID:  "abc123",
		SanityAPIVersion: "v2026-06-09",
		SanityDataset:    "production",
	}

	got, err := cfg.SanityQueryURL()
	if err != nil {
		t.Fatalf("SanityQueryURL() error = %v", err)
	}

	want := "https://abc123.api.sanity.io/v2026-06-09/data/query/production"
	if got != want {
		t.Fatalf("SanityQueryURL() = %q, want %q", got, want)
	}
}

func TestSanityQueryURL_Incomplete(t *testing.T) {
	_, err := (Config{}).SanityQueryURL()
	if err == nil {
		t.Fatal("expected error for incomplete config")
	}
}
