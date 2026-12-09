package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/knadh/koanf/parsers/yaml"
	"github.com/knadh/koanf/providers/confmap"
	"github.com/knadh/koanf/providers/file"
	"github.com/knadh/koanf/v2"
)

// Config - Application configuration
type Config struct {
	Log    string `koanf:"log"`
	Debug  bool   `koanf:"debug"`
	Gemini struct {
		APIKey         string `koanf:"api_key"`
		UseVertexAI    bool   `koanf:"use_vertex_ai"`
		Project        string `koanf:"project"`
		Location       string `koanf:"location"`
		ModelName      string `koanf:"model_name"`
		MaxTokens      int    `koanf:"max_tokens"`
		QueryTemplate  string `koanf:"query_template"`
		ThinkingLevel  string `koanf:"thinking_level"`
		ThinkingBudget *int   `koanf:"thinking_budget"`
	} `koanf:"gemini"`
	HTTP struct {
		Port             int      `koanf:"port"`
		EndpointPath     string   `koanf:"endpoint_path"`
		AuthToken        string   `koanf:"auth_token"`
		AllowedOrigins   []string `koanf:"allowed_origins"`
		HeartbeatSeconds int      `koanf:"heartbeat_seconds"`
	} `koanf:"http"`
}

func defaultValues() map[string]any {
	return map[string]any{
		"log":                    "",
		"debug":                  false,
		"gemini.use_vertex_ai":   false,
		"gemini.location":        "global",
		"gemini.model_name":      "gemini-4-hydrogen",
		"gemini.max_tokens":      5000,
		"gemini.thinking_level":  "",
		"http.port":              8080,
		"http.endpoint_path":     "/mcp",
		"http.heartbeat_seconds": 30,
	}
}

func envOverrides() (map[string]any, error) {
	m := map[string]any{}
	if v := os.Getenv("LOG_PATH"); v != "" {
		m["log"] = v
	}
	if v := os.Getenv("DEBUG"); v != "" {
		m["debug"] = v == "true" || v == "1"
	}
	if v := os.Getenv("GEMINI_API_KEY"); v != "" {
		m["gemini.api_key"] = v
	}
	if v := os.Getenv("GOOGLE_GENAI_USE_VERTEXAI"); v != "" {
		b, err := strconv.ParseBool(v)
		if err != nil {
			return nil, fmt.Errorf("invalid GOOGLE_GENAI_USE_VERTEXAI %q: must be a boolean", v)
		}
		m["gemini.use_vertex_ai"] = b
	}
	if v := os.Getenv("GOOGLE_CLOUD_PROJECT"); v != "" {
		m["gemini.project"] = v
	}
	if v := os.Getenv("GOOGLE_CLOUD_LOCATION"); v != "" {
		m["gemini.location"] = v
	}
	if v := os.Getenv("GEMINI_MODEL_NAME"); v != "" {
		m["gemini.model_name"] = v
	}
	if v := os.Getenv("GEMINI_MAX_TOKENS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			m["gemini.max_tokens"] = n
		}
	}
	if v := os.Getenv("GEMINI_QUERY_TEMPLATE"); v != "" {
		m["gemini.query_template"] = v
	}
	if v := os.Getenv("GEMINI_THINKING_LEVEL"); v != "" {
		m["gemini.thinking_level"] = v
	}
	if v := os.Getenv("HTTP_PORT"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			m["http.port"] = n
		}
	}
	if v := os.Getenv("HTTP_AUTH_TOKEN"); v != "" {
		m["http.auth_token"] = v
	}
	if v := os.Getenv("HTTP_ENDPOINT_PATH"); v != "" {
		m["http.endpoint_path"] = v
	}
	if v := os.Getenv("HTTP_ALLOWED_ORIGINS"); v != "" {
		m["http.allowed_origins"] = strings.Split(v, ",")
	}
	if v := os.Getenv("HTTP_HEARTBEAT_SECONDS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			m["http.heartbeat_seconds"] = n
		}
	}
	return m, nil
}

// LoadConfig - Load configuration file
func LoadConfig(path string) (*Config, error) {
	k := koanf.New(".")

	if err := k.Load(confmap.Provider(defaultValues(), "."), nil); err != nil {
		return nil, err
	}

	if err := k.Load(file.Provider(path), yaml.Parser()); err != nil {
		return nil, err
	}

	overrides, err := envOverrides()
	if err != nil {
		return nil, err
	}
	if len(overrides) > 0 {
		if err := k.Load(confmap.Provider(overrides, "."), nil); err != nil {
			return nil, err
		}
	}

	cfg := &Config{}
	if err := k.Unmarshal("", cfg); err != nil {
		return nil, err
	}

	// Handle ThinkingBudget separately since koanf doesn't support *int natively
	if v := os.Getenv("GEMINI_THINKING_BUDGET"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil {
			return nil, fmt.Errorf("invalid GEMINI_THINKING_BUDGET %q: must be an integer", v)
		}
		cfg.Gemini.ThinkingBudget = &n
	} else if k.Exists("gemini.thinking_budget") {
		n := k.Int("gemini.thinking_budget")
		cfg.Gemini.ThinkingBudget = &n
	}

	return cfg, nil
}
