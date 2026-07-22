package api

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/fynx-ai/fynx/internal/engine"
	"github.com/fynx-ai/fynx/pkg/schema"
)

func mustUnmarshalResponse(t *testing.T, body *bytes.Buffer, target any) {
	t.Helper()
	if err := json.Unmarshal(body.Bytes(), target); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
}

func setupTestHandler(t *testing.T) *Handler {
	t.Helper()

	classifier := engine.NewClassifier("test")

	// Add a test pack
	pack := &schema.CompiledPack{
		Manifest: schema.Manifest{
			PackID:  "test",
			Name:    "Test Pack",
			Version: "1.0.0",
		},
		Rules: []schema.CompiledRule{
			{
				ID:        "test-001",
				Path:      "test.spam",
				Severity:  "high",
				Rationale: "Test spam detection",
				Type:      "keyword_token",
				Keywords:  []string{"spam", "buy now"},
			},
		},
	}
	if err := classifier.LoadPack(pack); err != nil {
		t.Fatalf("load test pack: %v", err)
	}

	handler := NewHandler(classifier, Config{
		MaxTextLength:    100000,
		MaxBatchSize:     100,
		DefaultRateLimit: 1000,
		EnableDashboard:  true,
		Version:          "test",
	})

	// Add test API key
	handler.apiKeys.AddSimple("test-key")

	return handler
}

func TestHealthEndpoint(t *testing.T) {
	h := setupTestHandler(t)
	mux := http.NewServeMux()
	h.RegisterRoutes(mux)

	req := httptest.NewRequest("GET", "/health", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}

	var resp map[string]string
	mustUnmarshalResponse(t, w.Body, &resp)
	if resp["status"] != "ok" {
		t.Errorf("expected status ok, got %s", resp["status"])
	}
}

func TestVersionEndpoint(t *testing.T) {
	h := setupTestHandler(t)
	mux := http.NewServeMux()
	h.RegisterRoutes(mux)

	req := httptest.NewRequest("GET", "/version", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}

	var resp map[string]interface{}
	mustUnmarshalResponse(t, w.Body, &resp)
	if resp["engine_version"] != "test" {
		t.Errorf("expected engine_version test, got %v", resp["engine_version"])
	}
}

func TestClassifyEndpoint(t *testing.T) {
	h := setupTestHandler(t)
	mux := http.NewServeMux()
	h.RegisterRoutes(mux)

	tests := []struct {
		name           string
		body           string
		apiKey         string
		expectedStatus int
		checkLabels    bool
		hasLabels      bool
	}{
		{
			name:           "valid request with match",
			body:           `{"text": "This is spam content"}`,
			apiKey:         "test-key",
			expectedStatus: http.StatusOK,
			checkLabels:    true,
			hasLabels:      true,
		},
		{
			name:           "valid request no match",
			body:           `{"text": "Hello world"}`,
			apiKey:         "test-key",
			expectedStatus: http.StatusOK,
			checkLabels:    true,
			hasLabels:      false,
		},
		{
			name:           "missing auth",
			body:           `{"text": "test"}`,
			apiKey:         "",
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:           "invalid auth",
			body:           `{"text": "test"}`,
			apiKey:         "wrong-key",
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:           "empty text",
			body:           `{"text": ""}`,
			apiKey:         "test-key",
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "missing text field",
			body:           `{}`,
			apiKey:         "test-key",
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "invalid json",
			body:           `{invalid}`,
			apiKey:         "test-key",
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("POST", "/v1/classify", strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
			if tt.apiKey != "" {
				req.Header.Set("X-API-Key", tt.apiKey)
			}

			w := httptest.NewRecorder()
			mux.ServeHTTP(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("expected status %d, got %d: %s", tt.expectedStatus, w.Code, w.Body.String())
			}

			if tt.checkLabels && w.Code == http.StatusOK {
				var resp engine.ClassifyResponse
				mustUnmarshalResponse(t, w.Body, &resp)
				if tt.hasLabels && len(resp.Labels) == 0 {
					t.Error("expected labels, got none")
				}
				if !tt.hasLabels && len(resp.Labels) > 0 {
					t.Errorf("expected no labels, got %d", len(resp.Labels))
				}
			}
		})
	}
}

func TestClassifyBatchEndpoint(t *testing.T) {
	h := setupTestHandler(t)
	mux := http.NewServeMux()
	h.RegisterRoutes(mux)

	tests := []struct {
		name           string
		body           string
		expectedStatus int
		expectedCount  int
	}{
		{
			name:           "valid batch",
			body:           `{"items": [{"id": "1", "text": "spam content"}, {"id": "2", "text": "clean text"}]}`,
			expectedStatus: http.StatusOK,
			expectedCount:  2,
		},
		{
			name:           "empty items",
			body:           `{"items": []}`,
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "missing items",
			body:           `{}`,
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "single item",
			body:           `{"items": [{"id": "1", "text": "test"}]}`,
			expectedStatus: http.StatusOK,
			expectedCount:  1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("POST", "/v1/classify/batch", strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("X-API-Key", "test-key")

			w := httptest.NewRecorder()
			mux.ServeHTTP(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("expected status %d, got %d: %s", tt.expectedStatus, w.Code, w.Body.String())
			}

			if tt.expectedStatus == http.StatusOK {
				var resp BatchClassifyResponse
				mustUnmarshalResponse(t, w.Body, &resp)
				if len(resp.Results) != tt.expectedCount {
					t.Errorf("expected %d results, got %d", tt.expectedCount, len(resp.Results))
				}
			}
		})
	}
}

func TestPacksEndpoint(t *testing.T) {
	h := setupTestHandler(t)
	mux := http.NewServeMux()
	h.RegisterRoutes(mux)

	req := httptest.NewRequest("GET", "/v1/packs", nil)
	req.Header.Set("X-API-Key", "test-key")
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}

	var resp map[string]interface{}
	mustUnmarshalResponse(t, w.Body, &resp)
	packs, ok := resp["packs"].([]interface{})
	if !ok {
		t.Error("expected packs array in response")
	}
	if len(packs) != 1 {
		t.Errorf("expected 1 pack, got %d", len(packs))
	}
}

func TestPackDetailEndpoint(t *testing.T) {
	h := setupTestHandler(t)
	mux := http.NewServeMux()
	h.RegisterRoutes(mux)

	// Test existing pack
	req := httptest.NewRequest("GET", "/v1/packs/test", nil)
	req.Header.Set("X-API-Key", "test-key")
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d: %s", w.Code, w.Body.String())
	}

	// Test non-existing pack
	req = httptest.NewRequest("GET", "/v1/packs/nonexistent", nil)
	req.Header.Set("X-API-Key", "test-key")
	w = httptest.NewRecorder()
	mux.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("expected status 404, got %d", w.Code)
	}
}

func TestUsageEndpoint(t *testing.T) {
	h := setupTestHandler(t)
	mux := http.NewServeMux()
	h.RegisterRoutes(mux)

	req := httptest.NewRequest("GET", "/v1/usage", nil)
	req.Header.Set("X-API-Key", "test-key")
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}

	var resp map[string]interface{}
	mustUnmarshalResponse(t, w.Body, &resp)
	if _, ok := resp["requests"]; !ok {
		t.Error("expected requests field in response")
	}
}

func TestMethodNotAllowed(t *testing.T) {
	h := setupTestHandler(t)
	mux := http.NewServeMux()
	h.RegisterRoutes(mux)

	req := httptest.NewRequest("GET", "/v1/classify", nil)
	req.Header.Set("X-API-Key", "test-key")
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)

	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("expected status 405, got %d", w.Code)
	}
}

func TestPayloadTooLarge(t *testing.T) {
	h := NewHandler(engine.NewClassifier("test"), Config{
		MaxTextLength:    100, // Very small limit for testing
		MaxBatchSize:     100,
		DefaultRateLimit: 1000,
		Version:          "test",
	})
	h.apiKeys.AddSimple("test-key")

	mux := http.NewServeMux()
	h.RegisterRoutes(mux)

	largeText := strings.Repeat("a", 200)
	body := `{"text": "` + largeText + `"}`

	req := httptest.NewRequest("POST", "/v1/classify", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-API-Key", "test-key")
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)

	if w.Code != http.StatusRequestEntityTooLarge {
		t.Errorf("expected status 413, got %d: %s", w.Code, w.Body.String())
	}
}

func TestRateLimiting(t *testing.T) {
	h := NewHandler(engine.NewClassifier("test"), Config{
		MaxTextLength:    100000,
		MaxBatchSize:     100,
		DefaultRateLimit: 2, // Very low limit for testing
		Version:          "test",
	})
	h.apiKeys.Add(&APIKeyInfo{
		Key:       "limited-key",
		Tier:      "free",
		RateLimit: 2,
		Enabled:   true,
	})

	mux := http.NewServeMux()
	h.RegisterRoutes(mux)

	// Make requests until rate limited
	var lastStatus int
	for i := 0; i < 10; i++ {
		req := httptest.NewRequest("POST", "/v1/classify", strings.NewReader(`{"text": "test"}`))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-API-Key", "limited-key")
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, req)
		lastStatus = w.Code
		if w.Code == http.StatusTooManyRequests {
			break
		}
	}

	if lastStatus != http.StatusTooManyRequests {
		t.Errorf("expected to be rate limited (429), got %d", lastStatus)
	}
}

func TestDashboard(t *testing.T) {
	h := setupTestHandler(t)
	mux := http.NewServeMux()
	h.RegisterRoutes(mux)

	req := httptest.NewRequest("GET", "/dashboard", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}

	if !strings.Contains(w.Body.String(), "<!DOCTYPE html>") {
		t.Error("expected HTML response for dashboard")
	}
}

func TestIncludeMatchedText(t *testing.T) {
	h := setupTestHandler(t)
	mux := http.NewServeMux()
	h.RegisterRoutes(mux)

	// With include_matched_text = true
	req := httptest.NewRequest("POST", "/v1/classify", strings.NewReader(`{"text": "This is spam", "include_matched_text": true}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-API-Key", "test-key")
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}

	var resp engine.ClassifyResponse
	mustUnmarshalResponse(t, w.Body, &resp)

	if len(resp.Evidence) > 0 && len(resp.Evidence[0].Spans) > 0 {
		if resp.Evidence[0].Spans[0].Text == "" {
			t.Error("expected matched text in spans when include_matched_text is true")
		}
	}
}

func TestAuthenticationMethods(t *testing.T) {
	h := setupTestHandler(t)
	mux := http.NewServeMux()
	h.RegisterRoutes(mux)

	body := `{"text": "test"}`

	tests := []struct {
		name           string
		setAuth        func(*http.Request)
		expectedStatus int
	}{
		{
			name: "X-API-Key header",
			setAuth: func(r *http.Request) {
				r.Header.Set("X-API-Key", "test-key")
			},
			expectedStatus: http.StatusOK,
		},
		{
			name: "Authorization Bearer",
			setAuth: func(r *http.Request) {
				r.Header.Set("Authorization", "Bearer test-key")
			},
			expectedStatus: http.StatusOK,
		},
		{
			name: "Query parameter",
			setAuth: func(r *http.Request) {
				r.URL.RawQuery = "api_key=test-key"
			},
			expectedStatus: http.StatusOK,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("POST", "/v1/classify", strings.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			tt.setAuth(req)

			w := httptest.NewRecorder()
			mux.ServeHTTP(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("expected status %d, got %d: %s", tt.expectedStatus, w.Code, w.Body.String())
			}
		})
	}
}

// Silence unused import warning
var _ = context.Background
var _ = bytes.NewBuffer
