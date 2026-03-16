package testutil

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/joho/godotenv"
)

func RequireDatabaseSmokeTest(t *testing.T) {
	t.Helper()

	if os.Getenv("DATABASE_SMOKE_TEST") != "1" {
		t.Skip("set DATABASE_SMOKE_TEST=1 to run live database smoke test")
	}
}

func RequireGeminiSmokeTest(t *testing.T) {
	t.Helper()

	if os.Getenv("GEMINI_SMOKE_TEST") != "1" {
		t.Skip("set GEMINI_SMOKE_TEST=1 to run live Gemini smoke test")
	}
}

func TestDatabaseURL(t *testing.T) string {
	t.Helper()

	if databaseURL := os.Getenv("DATABASE_URL"); databaseURL != "" {
		return databaseURL
	}

	envPath := filepath.Join("..", "..", ".env")
	values, err := godotenv.Read(envPath)
	if err != nil {
		t.Fatalf("failed to read %s: %v", envPath, err)
	}

	databaseURL := values["DATABASE_URL"]
	if databaseURL == "" {
		t.Fatalf("DATABASE_URL is missing from %s", envPath)
	}

	return databaseURL
}

type GeminiConfig struct {
	APIKey  string
	Model   string
	BaseURL string
}

func TestGeminiConfig(t *testing.T) GeminiConfig {
	t.Helper()

	if apiKey := os.Getenv("GEMINI_API_KEY"); apiKey != "" {
		model := os.Getenv("GEMINI_MODEL")
		if model == "" {
			model = "gemini-2.5-flash"
		}
		baseURL := os.Getenv("GEMINI_BASE_URL")
		if baseURL == "" {
			baseURL = "https://generativelanguage.googleapis.com"
		}
		return GeminiConfig{
			APIKey:  apiKey,
			Model:   model,
			BaseURL: baseURL,
		}
	}

	envPath := filepath.Join("..", "..", ".env")
	values, err := godotenv.Read(envPath)
	if err != nil {
		t.Fatalf("failed to read %s: %v", envPath, err)
	}

	apiKey := values["GEMINI_API_KEY"]
	if apiKey == "" {
		t.Fatalf("GEMINI_API_KEY is missing from %s", envPath)
	}

	model := values["GEMINI_MODEL"]
	if model == "" {
		model = "gemini-2.5-flash"
	}

	baseURL := values["GEMINI_BASE_URL"]
	if baseURL == "" {
		baseURL = "https://generativelanguage.googleapis.com"
	}

	return GeminiConfig{
		APIKey:  apiKey,
		Model:   model,
		BaseURL: baseURL,
	}
}
