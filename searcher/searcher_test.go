package searcher

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"cloud.google.com/go/auth"
	search "github.com/cnosuke/go-gemini-grounded-search"
	"google.golang.org/genai"
	"google.golang.org/grpc/codes"
)

func TestWrapClientInitError(t *testing.T) {
	tests := []struct {
		name        string
		err         error
		useVertexAI bool
		wantContain string
		wantAbsent  string
	}{
		{
			name:        "vertex ai missing default credentials",
			err:         errors.New("failed to find default credentials: credentials: could not find default credentials"),
			useVertexAI: true,
			wantContain: "gcloud auth application-default login",
		},
		{
			name: "vertex ai auth token error",
			err: &auth.Error{
				Response: &http.Response{StatusCode: http.StatusBadRequest},
				Body:     []byte(`{"error": "invalid_grant"}`),
			},
			useVertexAI: true,
			wantContain: "gcloud auth application-default login",
		},
		{
			name: "vertex ai temporary auth server error does not suggest login",
			err: &auth.Error{
				Response: &http.Response{StatusCode: http.StatusServiceUnavailable},
				Body:     []byte("service unavailable"),
			},
			useVertexAI: true,
			wantContain: "failed to create Gemini client",
			wantAbsent:  "gcloud auth application-default login",
		},
		{
			name:        "gemini api missing api key does not suggest gcloud",
			err:         search.ErrMissingAPIKey,
			useVertexAI: false,
			wantContain: "GEMINI_API_KEY",
			wantAbsent:  "gcloud auth application-default login",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := wrapClientInitError(tt.err, tt.useVertexAI)
			if got == nil {
				t.Fatal("wrapClientInitError returned nil")
			}
			if !errors.Is(got, tt.err) {
				t.Errorf("wrapped error does not preserve original error via errors.Is")
			}
			if !strings.Contains(got.Error(), tt.wantContain) {
				t.Errorf("error = %q, want substring %q", got.Error(), tt.wantContain)
			}
			if tt.wantAbsent != "" && strings.Contains(got.Error(), tt.wantAbsent) {
				t.Errorf("error = %q, must not contain %q", got.Error(), tt.wantAbsent)
			}
		})
	}
}

func TestWrapSearchError(t *testing.T) {
	tests := []struct {
		name        string
		err         error
		useVertexAI bool
		wantContain string
		wantAbsent  string
	}{
		{
			name: "vertex ai expired refresh token (invalid_rapt)",
			err: fmt.Errorf("Post \"https://aiplatform.googleapis.com\": %w", &auth.Error{
				Response: &http.Response{StatusCode: http.StatusBadRequest},
				Body:     []byte(`{"error":"invalid_grant","error_description":"reauth related error (invalid_rapt)"}`),
			}),
			useVertexAI: true,
			wantContain: "gcloud auth application-default login",
		},
		{
			name: "vertex ai HTTP 401 genai.APIError",
			err: &search.APIError{
				StatusCode: codes.Unknown,
				Message:    "genai API call failed",
				Err: genai.APIError{
					Code:    http.StatusUnauthorized,
					Status:  "UNAUTHENTICATED",
					Message: "Request had invalid authentication credentials.",
				},
			},
			useVertexAI: true,
			wantContain: "gcloud auth application-default login",
		},
		{
			name: "vertex ai 400 non-auth error does not suggest login",
			err: &search.APIError{
				StatusCode: codes.Unknown,
				Message:    "genai API call failed",
				Err: genai.APIError{
					Code:    http.StatusBadRequest,
					Status:  "INVALID_ARGUMENT",
					Message: "Thinking level MINIMAL is not supported for this model.",
				},
			},
			useVertexAI: true,
			wantContain: "failed to generate grounded content",
			wantAbsent:  "gcloud auth application-default login",
		},
		{
			name: "vertex ai 403 permission denied does not misclassify as login needed",
			err: &search.APIError{
				StatusCode: codes.Unknown,
				Message:    "genai API call failed",
				Err: genai.APIError{
					Code:    http.StatusForbidden,
					Status:  "PERMISSION_DENIED",
					Message: "Permission 'aiplatform.endpoints.predict' denied",
				},
			},
			useVertexAI: true,
			wantContain: "failed to generate grounded content",
			wantAbsent:  "gcloud auth application-default login",
		},
		{
			name: "gemini api invalid api key suggests GEMINI_API_KEY",
			err: &search.APIError{
				StatusCode: codes.Unknown,
				Message:    "genai API call failed",
				Err: genai.APIError{
					Code:    http.StatusBadRequest,
					Status:  "INVALID_ARGUMENT",
					Message: "API key not valid. Please pass a valid API key.",
				},
			},
			useVertexAI: false,
			wantContain: "GEMINI_API_KEY",
			wantAbsent:  "gcloud auth application-default login",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := wrapSearchError(tt.err, tt.useVertexAI)
			if got == nil {
				t.Fatal("wrapSearchError returned nil")
			}
			if !errors.Is(got, tt.err) {
				t.Errorf("wrapped error does not preserve original error via errors.Is")
			}
			if !strings.Contains(got.Error(), tt.wantContain) {
				t.Errorf("error = %q, want substring %q", got.Error(), tt.wantContain)
			}
			if tt.wantAbsent != "" && strings.Contains(got.Error(), tt.wantAbsent) {
				t.Errorf("error = %q, must not contain %q", got.Error(), tt.wantAbsent)
			}
		})
	}
}
