package config

import (
	"os"
	"path/filepath"
	"testing"
)

func clearGeminiEnv(t *testing.T) {
	t.Helper()
	for _, key := range []string{
		"GEMINI_API_KEY",
		"GOOGLE_GENAI_USE_VERTEXAI",
		"GOOGLE_CLOUD_PROJECT",
		"GOOGLE_CLOUD_LOCATION",
		"GEMINI_MODEL_NAME",
		"GEMINI_MAX_TOKENS",
		"GEMINI_QUERY_TEMPLATE",
		"GEMINI_THINKING_LEVEL",
		"GEMINI_THINKING_BUDGET",
	} {
		t.Setenv(key, "")
	}
}

func writeTempConfig(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.yml")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("failed to write temp config: %v", err)
	}
	return path
}

func TestLoadConfigDefaults(t *testing.T) {
	clearGeminiEnv(t)
	path := writeTempConfig(t, "{}\n")

	cfg, err := LoadConfig(path)
	if err != nil {
		t.Fatalf("LoadConfig failed: %v", err)
	}

	if cfg.Gemini.ModelName != "gemini-4-hydrogen" {
		t.Errorf("ModelName = %q, want %q", cfg.Gemini.ModelName, "gemini-4-hydrogen")
	}
	if cfg.Gemini.UseVertexAI {
		t.Errorf("UseVertexAI = true, want false")
	}
	if cfg.Gemini.Location != "global" {
		t.Errorf("Location = %q, want %q", cfg.Gemini.Location, "global")
	}
}

func TestLoadConfigVertexAIFromYAML(t *testing.T) {
	clearGeminiEnv(t)
	path := writeTempConfig(t, `gemini:
  use_vertex_ai: true
  project: my-gcp-project
  location: us-central1
`)

	cfg, err := LoadConfig(path)
	if err != nil {
		t.Fatalf("LoadConfig failed: %v", err)
	}

	if !cfg.Gemini.UseVertexAI {
		t.Errorf("UseVertexAI = false, want true")
	}
	if cfg.Gemini.Project != "my-gcp-project" {
		t.Errorf("Project = %q, want %q", cfg.Gemini.Project, "my-gcp-project")
	}
	if cfg.Gemini.Location != "us-central1" {
		t.Errorf("Location = %q, want %q", cfg.Gemini.Location, "us-central1")
	}
}

func TestLoadConfigVertexAIFromEnv(t *testing.T) {
	clearGeminiEnv(t)
	path := writeTempConfig(t, `gemini:
  use_vertex_ai: false
  project: yaml-project
  location: us-central1
`)
	t.Setenv("GOOGLE_GENAI_USE_VERTEXAI", "true")
	t.Setenv("GOOGLE_CLOUD_PROJECT", "env-project")
	t.Setenv("GOOGLE_CLOUD_LOCATION", "asia-northeast1")

	cfg, err := LoadConfig(path)
	if err != nil {
		t.Fatalf("LoadConfig failed: %v", err)
	}

	if !cfg.Gemini.UseVertexAI {
		t.Errorf("UseVertexAI = false, want true")
	}
	if cfg.Gemini.Project != "env-project" {
		t.Errorf("Project = %q, want %q", cfg.Gemini.Project, "env-project")
	}
	if cfg.Gemini.Location != "asia-northeast1" {
		t.Errorf("Location = %q, want %q", cfg.Gemini.Location, "asia-northeast1")
	}
}

func TestLoadConfigVertexAIEnvFalseOverridesYAML(t *testing.T) {
	clearGeminiEnv(t)
	path := writeTempConfig(t, `gemini:
  use_vertex_ai: true
  project: yaml-project
`)
	t.Setenv("GOOGLE_GENAI_USE_VERTEXAI", "false")

	cfg, err := LoadConfig(path)
	if err != nil {
		t.Fatalf("LoadConfig failed: %v", err)
	}

	if cfg.Gemini.UseVertexAI {
		t.Errorf("UseVertexAI = true, want false")
	}
}

func TestLoadConfigInvalidUseVertexAIEnv(t *testing.T) {
	clearGeminiEnv(t)
	path := writeTempConfig(t, "{}\n")
	t.Setenv("GOOGLE_GENAI_USE_VERTEXAI", "not-a-bool")

	if _, err := LoadConfig(path); err == nil {
		t.Fatalf("LoadConfig succeeded, want error for invalid GOOGLE_GENAI_USE_VERTEXAI")
	}
}
