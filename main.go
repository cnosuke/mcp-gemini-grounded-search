package main

import (
	"context"
	"fmt"
	"os"

	"github.com/cnosuke/mcp-gemini-grounded-search/config"
	ierrors "github.com/cnosuke/mcp-gemini-grounded-search/internal/errors"
	"github.com/cnosuke/mcp-gemini-grounded-search/logger"
	"github.com/cnosuke/mcp-gemini-grounded-search/server"
	"github.com/urfave/cli/v3"
)

var (
	// Version and Revision are replaced when building.
	// To set specific version, edit Makefile.
	Version  = "0.0.1"
	Revision = "xxx"

	Name  = "mcp-gemini-grounded-search"
	Usage = "MCP server for Gemini grounded search"
)

func validateGeminiConfig(cfg *config.Config, hasCLIFlags bool) error {
	if cfg.Gemini.UseVertexAI {
		if cfg.Gemini.Project == "" {
			if hasCLIFlags {
				return fmt.Errorf("project is required for Vertex AI: set gemini.project in config.yml, or use the --project flag or the GOOGLE_CLOUD_PROJECT environment variable")
			}
			return fmt.Errorf("project is required for Vertex AI: set gemini.project in config.yml or the GOOGLE_CLOUD_PROJECT environment variable")
		}
		if cfg.Gemini.Location == "" {
			if hasCLIFlags {
				return fmt.Errorf("location is required for Vertex AI: set gemini.location in config.yml, or use the --location flag or the GOOGLE_CLOUD_LOCATION environment variable")
			}
			return fmt.Errorf("location is required for Vertex AI: set gemini.location in config.yml or the GOOGLE_CLOUD_LOCATION environment variable")
		}
		return nil
	}
	if cfg.Gemini.APIKey == "" {
		if hasCLIFlags {
			return fmt.Errorf("API key is required: set gemini.api_key in config.yml, use the --api-key flag or the GEMINI_API_KEY environment variable, or enable Vertex AI with --vertex")
		}
		return fmt.Errorf("API key is required: set gemini.api_key in config.yml or the GEMINI_API_KEY environment variable, or enable Vertex AI with gemini.use_vertex_ai / GOOGLE_GENAI_USE_VERTEXAI")
	}
	return nil
}

func main() {
	app := &cli.Command{
		Name:    Name,
		Usage:   Usage,
		Version: fmt.Sprintf("%s (%s)", Version, Revision),
		Commands: []*cli.Command{
			{
				Name:    "server",
				Aliases: []string{"s"},
				Usage:   "Start the MCP server for Gemini grounded search (stdio)",
				Flags: []cli.Flag{
					&cli.StringFlag{
						Name:    "config",
						Aliases: []string{"c"},
						Value:   "config.yml",
						Usage:   "path to the configuration file",
					},
					&cli.StringFlag{
						Name:    "log",
						Aliases: []string{"l"},
						Usage:   "path to log file (overrides config file)",
						Sources: cli.EnvVars("LOG_PATH"),
					},
					&cli.BoolFlag{
						Name:    "debug",
						Aliases: []string{"d"},
						Usage:   "enable debug logging (overrides config file)",
						Sources: cli.EnvVars("DEBUG"),
					},
					&cli.StringFlag{
						Name:    "api-key",
						Aliases: []string{"k"},
						Usage:   "Gemini API key (overrides config file; can also be set via GEMINI_API_KEY)",
					},
					&cli.BoolFlag{
						Name:    "vertex",
						Usage:   "use Gemini on Vertex AI with Application Default Credentials instead of an API key (overrides config file)",
						Sources: cli.EnvVars("GOOGLE_GENAI_USE_VERTEXAI"),
					},
					&cli.StringFlag{
						Name:    "project",
						Usage:   "Google Cloud project ID for Vertex AI (overrides config file)",
						Sources: cli.EnvVars("GOOGLE_CLOUD_PROJECT"),
					},
					&cli.StringFlag{
						Name:    "location",
						Usage:   "Vertex AI location (default: global; overrides config file)",
						Sources: cli.EnvVars("GOOGLE_CLOUD_LOCATION"),
					},
					&cli.StringFlag{
						Name:    "model",
						Aliases: []string{"m"},
						Usage:   "Gemini model name (overrides config file)",
						Sources: cli.EnvVars("GEMINI_MODEL_NAME"),
					},
					&cli.StringFlag{
						Name:    "thinking-level",
						Usage:   "Gemini thinking level: MINIMAL, LOW, MEDIUM, HIGH (Gemini 4 models do not support MINIMAL; overrides config file)",
						Sources: cli.EnvVars("GEMINI_THINKING_LEVEL"),
					},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					cfg, err := config.LoadConfig(cmd.String("config"))
					if err != nil {
						return ierrors.Wrap(err, "failed to load configuration file")
					}
					if cmd.IsSet("log") {
						cfg.Log = cmd.String("log")
					}
					if cmd.IsSet("debug") {
						cfg.Debug = cmd.Bool("debug")
					}
					if cmd.IsSet("api-key") {
						cfg.Gemini.APIKey = cmd.String("api-key")
					}
					if cmd.IsSet("vertex") {
						cfg.Gemini.UseVertexAI = cmd.Bool("vertex")
					}
					if cmd.IsSet("project") {
						cfg.Gemini.Project = cmd.String("project")
					}
					if cmd.IsSet("location") {
						cfg.Gemini.Location = cmd.String("location")
					}
					if cmd.IsSet("model") {
						cfg.Gemini.ModelName = cmd.String("model")
					}
					if cmd.IsSet("thinking-level") {
						cfg.Gemini.ThinkingLevel = cmd.String("thinking-level")
					}
					if cfg.Gemini.UseVertexAI && cmd.IsSet("api-key") {
						return fmt.Errorf("--api-key cannot be used with Vertex AI (--vertex, GOOGLE_GENAI_USE_VERTEXAI, or gemini.use_vertex_ai), which authenticates with Application Default Credentials")
					}
					if err := validateGeminiConfig(cfg, true); err != nil {
						return err
					}
					if err := logger.InitLogger(cfg.Debug, cfg.Log); err != nil {
						return ierrors.Wrap(err, "failed to initialize logger")
					}
					defer func() { _ = logger.Sync() }()
					return server.RunStdio(cfg, Name, Version, Revision)
				},
			},
			{
				Name:  "httpserver",
				Usage: "Start the MCP server for Gemini grounded search (Streamable HTTP)",
				Flags: []cli.Flag{
					&cli.StringFlag{
						Name:    "config",
						Aliases: []string{"c"},
						Value:   "config.yml",
						Usage:   "path to the configuration file",
					},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					cfg, err := config.LoadConfig(cmd.String("config"))
					if err != nil {
						return ierrors.Wrap(err, "failed to load configuration file")
					}
					if err := validateGeminiConfig(cfg, false); err != nil {
						return err
					}
					if err := logger.InitLogger(cfg.Debug, cfg.Log); err != nil {
						return ierrors.Wrap(err, "failed to initialize logger")
					}
					defer func() { _ = logger.Sync() }()
					return server.RunHTTP(cfg, Name, Version, Revision)
				},
			},
		},
	}

	if err := app.Run(context.Background(), os.Args); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
