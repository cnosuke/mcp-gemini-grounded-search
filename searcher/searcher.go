package searcher

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"cloud.google.com/go/auth"
	search "github.com/cnosuke/go-gemini-grounded-search"
	"github.com/cnosuke/mcp-gemini-grounded-search/config"
	ierrors "github.com/cnosuke/mcp-gemini-grounded-search/internal/errors"
	"go.uber.org/zap"
	"google.golang.org/genai"
	"google.golang.org/grpc/codes"
)

// Searcher - Search interface
type Searcher struct {
	client      *search.Client
	useVertexAI bool

	DefaultModel         string
	DefaultMaxTokens     int
	DefaultQueryTemplate string
}

// SearchResponse - Response for search results
type SearchResponse struct {
	Text       string       `json:"text"`
	Groundings []*Grounding `json:"groundings"`
}

// Grounding - Information about the source of the search content
type Grounding struct {
	Title  string `json:"title"`
	Domain string `json:"domain"`
	URL    string `json:"url"`
}

// NewSearcher - Create a new Searcher
func NewSearcher(ctx context.Context, cfg *config.Config) (*Searcher, error) {
	if cfg.Gemini.UseVertexAI {
		zap.S().Infow("creating new Searcher",
			"backend", "vertex_ai",
			"project", cfg.Gemini.Project,
			"location", cfg.Gemini.Location,
			"model_name", cfg.Gemini.ModelName)
	} else {
		zap.S().Infow("creating new Searcher",
			"backend", "gemini_api",
			"model_name", cfg.Gemini.ModelName)
	}

	opts := []search.ClientOption{
		search.WithModelName(cfg.Gemini.ModelName),
		search.WithNoRedirection(),
	}

	if tc := buildThinkingConfig(cfg); tc != nil {
		opts = append(opts, search.WithDefaultThinkingConfig(tc))
		budgetLog := "<nil>"
		if tc.ThinkingBudget != nil {
			budgetLog = fmt.Sprintf("%d", *tc.ThinkingBudget)
		}
		zap.S().Infow("ThinkingConfig enabled",
			"thinking_level", tc.ThinkingLevel,
			"thinking_budget", budgetLog)
	}

	var (
		client *search.Client
		err    error
	)
	if cfg.Gemini.UseVertexAI {
		client, err = search.NewVertexAIClient(ctx, cfg.Gemini.Project, cfg.Gemini.Location, opts...)
	} else {
		client, err = search.NewClient(ctx, cfg.Gemini.APIKey, opts...)
	}
	if err != nil {
		return nil, wrapClientInitError(err, cfg.Gemini.UseVertexAI)
	}

	defaultMaxTokens := cfg.Gemini.MaxTokens
	if defaultMaxTokens <= 0 {
		defaultMaxTokens = 5000 // Default value if not set
	}

	return &Searcher{
		client:               client,
		useVertexAI:          cfg.Gemini.UseVertexAI,
		DefaultMaxTokens:     defaultMaxTokens,
		DefaultModel:         cfg.Gemini.ModelName,
		DefaultQueryTemplate: cfg.Gemini.QueryTemplate,
	}, nil
}

// Search - Perform a search with the given query and max token limit
func (s *Searcher) Search(ctx context.Context, query string, maxTokens int, thinkingLevel string) (*SearchResponse, error) {
	if maxTokens <= 0 {
		maxTokens = s.DefaultMaxTokens
	}
	zap.S().Debugw("executing search",
		"query", query,
		"max_tokens", maxTokens,
		"thinking_level", thinkingLevel)

	zero := float32(0.0)
	t := int32(maxTokens)

	if s.DefaultQueryTemplate != "" {
		query = fmt.Sprintf(s.DefaultQueryTemplate, query)
	}

	// Set parameters for the search
	params := &search.GenerationParams{
		Prompt:          query,
		ModelName:       s.DefaultModel,
		Temperature:     &zero,
		MaxOutputTokens: &t,
	}

	if thinkingLevel != "" {
		params.ThinkingConfig = &search.ThinkingConfig{
			ThinkingLevel: search.ThinkingLevel(thinkingLevel),
		}
	}

	// Execute the search
	result, err := s.client.GenerateGroundedContentWithParams(ctx, params)
	if err != nil {
		if apiErr, ok := search.GetAPIError(err); ok {
			zap.S().Errorw("API error in search",
				"status_code", apiErr.StatusCode,
				"message", apiErr.Message)
		} else if search.IsContentBlockedError(err) {
			zap.S().Errorw("content blocked error in search",
				"error", err)
		}
		return nil, wrapSearchError(err, s.useVertexAI)
	}

	// Create response
	response := &SearchResponse{
		Text:       result.GeneratedText,
		Groundings: make([]*Grounding, 0, len(result.GroundingAttributions)),
	}

	// Add groundings
	for _, attr := range result.GroundingAttributions {
		response.Groundings = append(response.Groundings, &Grounding{
			Title:  attr.Title,
			Domain: attr.Domain,
			URL:    attr.URL,
		})
	}

	return response, nil
}

func buildThinkingConfig(cfg *config.Config) *search.ThinkingConfig {
	hasLevel := cfg.Gemini.ThinkingLevel != ""
	hasBudget := cfg.Gemini.ThinkingBudget != nil

	if !hasLevel && !hasBudget {
		return nil
	}

	tc := &search.ThinkingConfig{}

	if hasLevel {
		tc.ThinkingLevel = search.ThinkingLevel(cfg.Gemini.ThinkingLevel)
	}

	if hasBudget {
		b := *cfg.Gemini.ThinkingBudget
		if b < 0 || b > int(^int32(0)>>1) {
			zap.S().Warnw("thinking_budget out of int32 range, clamping", "original", b)
			if b < 0 {
				b = 0
			} else {
				b = int(^int32(0) >> 1)
			}
		}
		budget := int32(b)
		tc.ThinkingBudget = &budget
	}

	return tc
}

// ToJSON - Convert search response to JSON string
func (r *SearchResponse) ToJSON() (string, error) {
	bytes, err := json.Marshal(r)
	if err != nil {
		return "", ierrors.Wrap(err, "failed to marshal response to JSON")
	}
	return string(bytes), nil
}

func wrapClientInitError(err error, useVertexAI bool) error {
	if useVertexAI && isVertexAIAuthError(err) {
		return fmt.Errorf("authentication failed for Vertex AI: Application Default Credentials are missing or invalid; please run `gcloud auth application-default login` (or configure GOOGLE_APPLICATION_CREDENTIALS): %w", err)
	}
	if !useVertexAI && isGeminiAPIAuthError(err) {
		return fmt.Errorf("authentication failed for Gemini API: please verify that GEMINI_API_KEY (or gemini.api_key in config.yml) is valid: %w", err)
	}
	return ierrors.Wrap(err, "failed to create Gemini client")
}

func wrapSearchError(err error, useVertexAI bool) error {
	if useVertexAI && isVertexAIAuthError(err) {
		return fmt.Errorf("authentication failed for Vertex AI: Application Default Credentials are missing, expired, or require re-authentication; please run `gcloud auth application-default login` and restart the MCP server to reload credentials: %w", err)
	}
	if !useVertexAI && isGeminiAPIAuthError(err) {
		return fmt.Errorf("authentication failed for Gemini API: please verify that GEMINI_API_KEY (or gemini.api_key in config.yml) is valid: %w", err)
	}
	return ierrors.Wrap(err, "failed to generate grounded content")
}

func isVertexAIAuthError(err error) bool {
	if err == nil {
		return false
	}

	var authErr *auth.Error
	if errors.As(err, &authErr) {
		return !authErr.Temporary()
	}

	if isUnauthorizedError(err) {
		return true
	}

	// credentials.DetectDefault and some OAuth2 errors do not expose typed errors.
	msg := strings.ToLower(err.Error())
	for _, substr := range []string{
		"could not find default credentials",
		"failed to find default credentials",
		"invalid_grant",
		"invalid_rapt",
		"reauth related error",
		"token expired",
	} {
		if strings.Contains(msg, substr) {
			return true
		}
	}

	return false
}

func isGeminiAPIAuthError(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, search.ErrMissingAPIKey) {
		return true
	}
	if isUnauthorizedError(err) {
		return true
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "api_key_invalid") || strings.Contains(msg, "api key not valid")
}

func isUnauthorizedError(err error) bool {
	var genaiErr genai.APIError
	if errors.As(err, &genaiErr) {
		if genaiErr.Code == http.StatusUnauthorized || strings.EqualFold(genaiErr.Status, "UNAUTHENTICATED") {
			return true
		}
	}
	var genaiErrPtr *genai.APIError
	if errors.As(err, &genaiErrPtr) && genaiErrPtr != nil {
		if genaiErrPtr.Code == http.StatusUnauthorized || strings.EqualFold(genaiErrPtr.Status, "UNAUTHENTICATED") {
			return true
		}
	}
	if apiErr, ok := search.GetAPIError(err); ok {
		if apiErr.StatusCode == codes.Unauthenticated {
			return true
		}
	}
	return false
}
