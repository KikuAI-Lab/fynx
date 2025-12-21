// Package api provides the HTTP API handlers for Fynx.
package api

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/fynx-ai/fynx/internal/engine"
)

// contextKey is a typed key for context values to avoid collisions.
type contextKey int

const (
	// ctxKeyAPIKey is the context key for the API key string.
	ctxKeyAPIKey contextKey = iota
	// ctxKeyKeyInfo is the context key for the APIKeyInfo.
	ctxKeyKeyInfo
)

// Handler provides HTTP handlers for the Fynx API.
type Handler struct {
	classifier *engine.Classifier
	apiKeys    *APIKeyManager
	rateLimiter *RateLimiter
	usage      *UsageTracker
	metrics    *Metrics
	config     Config
}

// Config configures the API handler.
type Config struct {
	MaxTextLength     int
	MaxBatchSize      int
	DefaultRateLimit  int
	EnableDashboard   bool
	Version           string
}

// Metrics tracks API metrics.
type Metrics struct {
	RequestsTotal   atomic.Int64
	RequestsSuccess atomic.Int64
	RequestsError   atomic.Int64
	TextsClassified atomic.Int64
	LatencySum      atomic.Int64
	LatencyCount    atomic.Int64
}

// NewHandler creates a new API handler.
func NewHandler(classifier *engine.Classifier, cfg Config) *Handler {
	if cfg.MaxTextLength == 0 {
		cfg.MaxTextLength = 100000
	}
	if cfg.MaxBatchSize == 0 {
		cfg.MaxBatchSize = 100
	}
	if cfg.DefaultRateLimit == 0 {
		cfg.DefaultRateLimit = 1000 // per minute
	}

	return &Handler{
		classifier:  classifier,
		apiKeys:     NewAPIKeyManager(),
		rateLimiter: NewRateLimiter(cfg.DefaultRateLimit),
		usage:       NewUsageTracker(),
		metrics:     &Metrics{},
		config:      cfg,
	}
}

// AddAPIKey adds an API key to the manager.
func (h *Handler) AddAPIKey(key string) {
	h.apiKeys.AddSimple(key)
}

// RegisterRoutes registers all API routes.
func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	// Health endpoints (no auth)
	mux.HandleFunc("/health", h.methodHandler("GET", h.handleHealth))
	mux.HandleFunc("/healthz", h.methodHandler("GET", h.handleHealth))
	mux.HandleFunc("/readyz", h.methodHandler("GET", h.handleReady))
	mux.HandleFunc("/version", h.methodHandler("GET", h.handleVersion))
	mux.HandleFunc("/metrics", h.methodHandler("GET", h.handleMetrics))

	// API v1 endpoints
	mux.HandleFunc("/v1/classify/batch", h.methodHandler("POST", h.withAuth(h.handleBatchClassify)))
	mux.HandleFunc("/v1/classify", h.methodHandler("POST", h.withAuth(h.handleClassify)))
	mux.HandleFunc("/v1/packs/", h.withAuth(h.handlePackRoutes))
	mux.HandleFunc("/v1/packs", h.methodHandler("GET", h.withAuth(h.handleListPacks)))
	mux.HandleFunc("/v1/usage", h.methodHandler("GET", h.withAuth(h.handleUsage)))

	// Legacy endpoints (for backward compatibility)
	mux.HandleFunc("/classify", h.methodHandler("POST", h.withAuth(h.handleClassify)))

	// Dashboard (if enabled)
	if h.config.EnableDashboard {
		mux.HandleFunc("/dashboard", h.handleDashboard)
		mux.HandleFunc("/dashboard/", h.handleDashboard)
	}
}

func (h *Handler) methodHandler(method string, handler http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != method {
			h.errorResponse(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "method not allowed")
			return
		}
		handler(w, r)
	}
}

func (h *Handler) handlePackRoutes(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/v1/packs/")
	parts := strings.Split(path, "/")
	
	if len(parts) == 0 || parts[0] == "" {
		h.handleListPacks(w, r)
		return
	}
	
	packID := parts[0]
	if len(parts) == 1 {
		h.handleGetPackByID(w, r, packID)
		return
	}
	
	if len(parts) == 2 && parts[1] == "taxonomy" {
		h.handleGetTaxonomyByID(w, r, packID)
		return
	}
	
	h.errorResponse(w, http.StatusNotFound, "NOT_FOUND", "endpoint not found")
}

func (h *Handler) handleGetPackByID(w http.ResponseWriter, r *http.Request, packID string) {
	pack := h.classifier.GetPack(packID)
	if pack == nil {
		h.errorResponse(w, http.StatusNotFound, "NOT_FOUND", "pack not found")
		return
	}

	rules := make([]RuleSummary, 0, len(pack.Rules))
	for _, rule := range pack.Rules {
		rules = append(rules, RuleSummary{
			ID:        rule.ID,
			Path:      rule.Path,
			Severity:  rule.Severity,
			Rationale: rule.Rationale,
			Type:      rule.Type,
		})
	}

	detail := PackDetail{
		ID:            pack.ID,
		Name:          pack.Name,
		Description:   pack.Description,
		Version:       pack.Version,
		SchemaVersion: pack.SchemaVersion,
		RuleCount:     len(pack.Rules),
		Taxonomy:      pack.Taxonomy,
		Rules:         rules,
	}

	h.jsonResponse(w, http.StatusOK, detail)
}

func (h *Handler) handleGetTaxonomyByID(w http.ResponseWriter, r *http.Request, packID string) {
	pack := h.classifier.GetPack(packID)
	if pack == nil {
		h.errorResponse(w, http.StatusNotFound, "NOT_FOUND", "pack not found")
		return
	}

	tree := buildTaxonomyTree(pack.Taxonomy)

	h.jsonResponse(w, http.StatusOK, map[string]any{
		"pack_id":  packID,
		"taxonomy": tree,
	})
}

// Middleware for authentication
func (h *Handler) withAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		apiKey := h.extractAPIKey(r)
		
		// If no API keys configured, allow all requests
		if h.apiKeys.Count() == 0 {
			next(w, r)
			return
		}

		if apiKey == "" {
			h.errorResponse(w, http.StatusUnauthorized, "UNAUTHORIZED", "missing API key")
			return
		}

		keyInfo, ok := h.apiKeys.Validate(apiKey)
		if !ok {
			h.errorResponse(w, http.StatusUnauthorized, "UNAUTHORIZED", "invalid API key")
			return
		}

		// Check rate limit
		if !h.rateLimiter.Allow(apiKey, keyInfo.RateLimit) {
			w.Header().Set("X-RateLimit-Limit", fmt.Sprintf("%d", keyInfo.RateLimit))
			w.Header().Set("X-RateLimit-Remaining", "0")
			w.Header().Set("Retry-After", "60")
			h.errorResponse(w, http.StatusTooManyRequests, "RATE_LIMITED", "rate limit exceeded")
			return
		}

		// Add key info to context using typed keys
		ctx := context.WithValue(r.Context(), ctxKeyAPIKey, apiKey)
		ctx = context.WithValue(ctx, ctxKeyKeyInfo, keyInfo)
		next(w, r.WithContext(ctx))
	}
}

func (h *Handler) extractAPIKey(r *http.Request) string {
	// Check X-API-Key header
	if key := r.Header.Get("X-API-Key"); key != "" {
		return key
	}
	// Check Authorization header
	auth := r.Header.Get("Authorization")
	if strings.HasPrefix(auth, "Bearer ") {
		return strings.TrimPrefix(auth, "Bearer ")
	}
	// Check query parameter (for RapidAPI)
	if key := r.URL.Query().Get("api_key"); key != "" {
		return key
	}
	return ""
}

// POST /v1/classify
func (h *Handler) handleClassify(w http.ResponseWriter, r *http.Request) {
	h.metrics.RequestsTotal.Add(1)
	start := time.Now()

	var req ClassifyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.metrics.RequestsError.Add(1)
		h.errorResponse(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid request body")
		return
	}

	if req.Text == "" {
		h.metrics.RequestsError.Add(1)
		h.errorResponse(w, http.StatusBadRequest, "INVALID_REQUEST", "text is required")
		return
	}

	if len(req.Text) > h.config.MaxTextLength {
		h.metrics.RequestsError.Add(1)
		h.errorResponse(w, http.StatusRequestEntityTooLarge, "PAYLOAD_TOO_LARGE", "text exceeds maximum length")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	result, err := h.classifier.Classify(ctx, &engine.ClassifyRequest{
		Text:               req.Text,
		IncludeMatchedText: req.IncludeMatchedText,
		RequestID:          req.RequestID,
	})
	if err != nil {
		h.metrics.RequestsError.Add(1)
		h.errorResponse(w, http.StatusInternalServerError, "INTERNAL_ERROR", "classification failed")
		return
	}

	h.metrics.RequestsSuccess.Add(1)
	h.metrics.TextsClassified.Add(1)
	h.metrics.LatencySum.Add(time.Since(start).Milliseconds())
	h.metrics.LatencyCount.Add(1)

	// Track usage
	if apiKey, ok := r.Context().Value(ctxKeyAPIKey).(string); ok {
		h.usage.Track(apiKey, 1)
	}

	h.jsonResponse(w, http.StatusOK, result)
}

// POST /v1/classify/batch
func (h *Handler) handleBatchClassify(w http.ResponseWriter, r *http.Request) {
	h.metrics.RequestsTotal.Add(1)
	start := time.Now()

	var req BatchClassifyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.metrics.RequestsError.Add(1)
		h.errorResponse(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid request body")
		return
	}

	if len(req.Items) == 0 {
		h.metrics.RequestsError.Add(1)
		h.errorResponse(w, http.StatusBadRequest, "INVALID_REQUEST", "items array is required")
		return
	}

	if len(req.Items) > h.config.MaxBatchSize {
		h.metrics.RequestsError.Add(1)
		h.errorResponse(w, http.StatusBadRequest, "INVALID_REQUEST", 
			fmt.Sprintf("batch size exceeds maximum of %d", h.config.MaxBatchSize))
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 60*time.Second)
	defer cancel()

	results := make([]BatchResult, len(req.Items))
	var wg sync.WaitGroup
	
	// Process in parallel with limited concurrency
	sem := make(chan struct{}, 10)
	
	for i, item := range req.Items {
		wg.Add(1)
		go func(idx int, it BatchItem) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			if len(it.Text) > h.config.MaxTextLength {
				results[idx] = BatchResult{
					ID:    it.ID,
					Error: "text exceeds maximum length",
				}
				return
			}

			result, err := h.classifier.Classify(ctx, &engine.ClassifyRequest{
				Text:               it.Text,
				IncludeMatchedText: req.IncludeMatchedText,
			})
			if err != nil {
				results[idx] = BatchResult{
					ID:    it.ID,
					Error: "classification failed",
				}
				return
			}

			results[idx] = BatchResult{
				ID:       it.ID,
				Labels:   result.Labels,
				Evidence: result.Evidence,
			}
		}(i, item)
	}
	
	wg.Wait()

	h.metrics.RequestsSuccess.Add(1)
	h.metrics.TextsClassified.Add(int64(len(req.Items)))
	h.metrics.LatencySum.Add(time.Since(start).Milliseconds())
	h.metrics.LatencyCount.Add(1)

	// Track usage
	if apiKey, ok := r.Context().Value(ctxKeyAPIKey).(string); ok {
		h.usage.Track(apiKey, len(req.Items))
	}

	resp := BatchClassifyResponse{
		Results: results,
		Meta: BatchMeta{
			Total:      len(req.Items),
			Processed:  len(results),
			DurationMs: int(time.Since(start).Milliseconds()),
		},
	}

	h.jsonResponse(w, http.StatusOK, resp)
}

// GET /v1/packs
func (h *Handler) handleListPacks(w http.ResponseWriter, r *http.Request) {
	packs := h.classifier.GetPacks()
	summaries := make([]PackSummary, 0, len(packs))
	
	for _, p := range packs {
		summaries = append(summaries, PackSummary{
			ID:        p.ID,
			Name:      p.Name,
			Version:   p.Version,
			RuleCount: len(p.Rules),
			Channel:   p.Channel,
		})
	}

	h.jsonResponse(w, http.StatusOK, map[string]any{"packs": summaries})
}

// GET /v1/packs/{packId}
func (h *Handler) handleGetPack(w http.ResponseWriter, r *http.Request) {
	packID := r.PathValue("packId")
	pack := h.classifier.GetPack(packID)
	if pack == nil {
		h.errorResponse(w, http.StatusNotFound, "NOT_FOUND", "pack not found")
		return
	}

	rules := make([]RuleSummary, 0, len(pack.Rules))
	for _, rule := range pack.Rules {
		rules = append(rules, RuleSummary{
			ID:        rule.ID,
			Path:      rule.Path,
			Severity:  rule.Severity,
			Rationale: rule.Rationale,
			Type:      rule.Type,
		})
	}

	detail := PackDetail{
		ID:            pack.ID,
		Name:          pack.Name,
		Description:   pack.Description,
		Version:       pack.Version,
		SchemaVersion: pack.SchemaVersion,
		RuleCount:     len(pack.Rules),
		Taxonomy:      pack.Taxonomy,
		Rules:         rules,
	}

	h.jsonResponse(w, http.StatusOK, detail)
}

// GET /v1/packs/{packId}/taxonomy
func (h *Handler) handleGetTaxonomy(w http.ResponseWriter, r *http.Request) {
	packID := r.PathValue("packId")
	pack := h.classifier.GetPack(packID)
	if pack == nil {
		h.errorResponse(w, http.StatusNotFound, "NOT_FOUND", "pack not found")
		return
	}

	// Build taxonomy tree
	tree := buildTaxonomyTree(pack.Taxonomy)

	h.jsonResponse(w, http.StatusOK, map[string]any{
		"pack_id":  packID,
		"taxonomy": tree,
	})
}

// GET /v1/usage
func (h *Handler) handleUsage(w http.ResponseWriter, r *http.Request) {
	apiKey, _ := r.Context().Value(ctxKeyAPIKey).(string)
	keyInfo, _ := r.Context().Value(ctxKeyKeyInfo).(*APIKeyInfo)

	usage := h.usage.Get(apiKey)
	limit := 10000 // default
	if keyInfo != nil {
		limit = keyInfo.MonthlyLimit
	}

	now := time.Now()
	// Use AddDate to properly handle year rollover (e.g., December -> January)
	resetAt := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC).AddDate(0, 1, 0)

	h.jsonResponse(w, http.StatusOK, map[string]any{
		"period":           now.Format("2006-01"),
		"requests":         usage.Requests,
		"texts_classified": usage.TextsClassified,
		"limit":            limit,
		"remaining":        max(0, limit-usage.TextsClassified),
		"reset_at":         resetAt.Format(time.RFC3339),
	})
}

// GET /health
func (h *Handler) handleHealth(w http.ResponseWriter, r *http.Request) {
	h.jsonResponse(w, http.StatusOK, map[string]string{"status": "ok"})
}

// GET /readyz
func (h *Handler) handleReady(w http.ResponseWriter, r *http.Request) {
	packs := h.classifier.PackVersions()
	status := "ok"
	if len(packs) == 0 {
		status = "no_packs"
	}
	h.jsonResponse(w, http.StatusOK, map[string]any{
		"status":       status,
		"packs_loaded": len(packs),
	})
}

// GET /version
func (h *Handler) handleVersion(w http.ResponseWriter, r *http.Request) {
	h.jsonResponse(w, http.StatusOK, map[string]any{
		"engine_version": h.config.Version,
		"pack_versions":  h.classifier.PackVersions(),
	})
}

// GET /metrics
func (h *Handler) handleMetrics(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; version=0.0.4")
	
	avgLatency := float64(0)
	if count := h.metrics.LatencyCount.Load(); count > 0 {
		avgLatency = float64(h.metrics.LatencySum.Load()) / float64(count)
	}

	fmt.Fprintf(w, "# HELP fynx_requests_total Total number of API requests\n")
	fmt.Fprintf(w, "# TYPE fynx_requests_total counter\n")
	fmt.Fprintf(w, "fynx_requests_total %d\n", h.metrics.RequestsTotal.Load())
	
	fmt.Fprintf(w, "# HELP fynx_requests_success_total Total successful requests\n")
	fmt.Fprintf(w, "# TYPE fynx_requests_success_total counter\n")
	fmt.Fprintf(w, "fynx_requests_success_total %d\n", h.metrics.RequestsSuccess.Load())
	
	fmt.Fprintf(w, "# HELP fynx_requests_error_total Total failed requests\n")
	fmt.Fprintf(w, "# TYPE fynx_requests_error_total counter\n")
	fmt.Fprintf(w, "fynx_requests_error_total %d\n", h.metrics.RequestsError.Load())
	
	fmt.Fprintf(w, "# HELP fynx_texts_classified_total Total texts classified\n")
	fmt.Fprintf(w, "# TYPE fynx_texts_classified_total counter\n")
	fmt.Fprintf(w, "fynx_texts_classified_total %d\n", h.metrics.TextsClassified.Load())
	
	fmt.Fprintf(w, "# HELP fynx_latency_avg_ms Average latency in milliseconds\n")
	fmt.Fprintf(w, "# TYPE fynx_latency_avg_ms gauge\n")
	fmt.Fprintf(w, "fynx_latency_avg_ms %.2f\n", avgLatency)
	
	fmt.Fprintf(w, "# HELP fynx_packs_loaded Number of loaded policy packs\n")
	fmt.Fprintf(w, "# TYPE fynx_packs_loaded gauge\n")
	fmt.Fprintf(w, "fynx_packs_loaded %d\n", len(h.classifier.PackVersions()))
}

// Dashboard handler
func (h *Handler) handleDashboard(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write([]byte(dashboardHTML))
}

// Helper functions
func (h *Handler) jsonResponse(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		slog.Error("failed to encode JSON response", "error", err)
	}
}

func (h *Handler) errorResponse(w http.ResponseWriter, status int, code, message string) {
	h.jsonResponse(w, status, map[string]string{
		"error": message,
		"code":  code,
	})
}

func buildTaxonomyTree(paths []string) []TaxonomyNode {
	// Build a tree from flat paths
	root := make(map[string]*TaxonomyNode)
	
	for _, path := range paths {
		parts := strings.Split(path, ".")
		current := root
		
		for i, part := range parts {
			fullPath := strings.Join(parts[:i+1], ".")
			if _, exists := current[part]; !exists {
				current[part] = &TaxonomyNode{
					Path:     fullPath,
					Children: make(map[string]*TaxonomyNode),
				}
			}
			if i < len(parts)-1 {
				current = current[part].Children
			}
		}
	}
	
	return flattenTree(root)
}

func flattenTree(nodes map[string]*TaxonomyNode) []TaxonomyNode {
	result := make([]TaxonomyNode, 0, len(nodes))
	for _, node := range nodes {
		flat := TaxonomyNode{
			Path:      node.Path,
			ChildList: flattenTree(node.Children),
		}
		result = append(result, flat)
	}
	return result
}

// Types
type ClassifyRequest struct {
	Text               string   `json:"text"`
	RequestID          string   `json:"request_id,omitempty"`
	IncludeMatchedText bool     `json:"include_matched_text,omitempty"`
	Packs              []string `json:"packs,omitempty"`
}

type BatchClassifyRequest struct {
	Items              []BatchItem `json:"items"`
	IncludeMatchedText bool        `json:"include_matched_text,omitempty"`
}

type BatchItem struct {
	ID   string `json:"id,omitempty"`
	Text string `json:"text"`
}

type BatchClassifyResponse struct {
	Results []BatchResult `json:"results"`
	Meta    BatchMeta     `json:"meta"`
}

type BatchResult struct {
	ID       string            `json:"id,omitempty"`
	Labels   []engine.Label    `json:"labels,omitempty"`
	Evidence []engine.Evidence `json:"evidence,omitempty"`
	Error    string            `json:"error,omitempty"`
}

type BatchMeta struct {
	Total      int `json:"total"`
	Processed  int `json:"processed"`
	DurationMs int `json:"duration_ms"`
}

type PackSummary struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Version   string `json:"version"`
	RuleCount int    `json:"rule_count"`
	Channel   string `json:"channel"`
}

type PackDetail struct {
	ID            string        `json:"id"`
	Name          string        `json:"name"`
	Description   string        `json:"description"`
	Version       string        `json:"version"`
	SchemaVersion string        `json:"schema_version"`
	RuleCount     int           `json:"rule_count"`
	Taxonomy      []string      `json:"taxonomy"`
	Rules         []RuleSummary `json:"rules"`
}

type RuleSummary struct {
	ID        string `json:"id"`
	Path      string `json:"path"`
	Severity  string `json:"severity"`
	Rationale string `json:"rationale"`
	Type      string `json:"type"`
}

type TaxonomyNode struct {
	Path     string                   `json:"path"`
	Children map[string]*TaxonomyNode `json:"-"`
	ChildList []TaxonomyNode          `json:"children,omitempty"`
}
