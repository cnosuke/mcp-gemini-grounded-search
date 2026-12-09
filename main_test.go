package main

import (
	"testing"

	"github.com/cnosuke/mcp-gemini-grounded-search/config"
)

func TestValidateGeminiConfig(t *testing.T) {
	tests := []struct {
		name        string
		cfg         func() *config.Config
		hasCLIFlags bool
		wantErr     bool
	}{
		{
			name: "gemini api with api key",
			cfg: func() *config.Config {
				c := &config.Config{}
				c.Gemini.APIKey = "test-key"
				return c
			},
			hasCLIFlags: true,
			wantErr:     false,
		},
		{
			name: "gemini api missing api key",
			cfg: func() *config.Config {
				return &config.Config{}
			},
			hasCLIFlags: true,
			wantErr:     true,
		},
		{
			name: "vertex ai valid",
			cfg: func() *config.Config {
				c := &config.Config{}
				c.Gemini.UseVertexAI = true
				c.Gemini.Project = "my-project"
				c.Gemini.Location = "global"
				return c
			},
			hasCLIFlags: true,
			wantErr:     false,
		},
		{
			name: "vertex ai missing project",
			cfg: func() *config.Config {
				c := &config.Config{}
				c.Gemini.UseVertexAI = true
				c.Gemini.Location = "global"
				return c
			},
			hasCLIFlags: false,
			wantErr:     true,
		},
		{
			name: "vertex ai missing location",
			cfg: func() *config.Config {
				c := &config.Config{}
				c.Gemini.UseVertexAI = true
				c.Gemini.Project = "my-project"
				return c
			},
			hasCLIFlags: true,
			wantErr:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateGeminiConfig(tt.cfg(), tt.hasCLIFlags)
			if (err != nil) != tt.wantErr {
				t.Errorf("validateGeminiConfig() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
