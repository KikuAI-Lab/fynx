// Package engine implements the Fynx classification engine.
// It loads compiled policy packs and matches text against rules,
// returning deterministic labels and evidence.
package engine

import "context"

// Engine is the main classification engine.
type Engine struct {
	packs []Pack
}

// Pack represents a loaded policy pack.
type Pack struct {
	ID      string
	Version string
	Rules   []Rule
}

// Rule represents a single classification rule.
type Rule struct {
	ID        string
	Path      string
	Severity  string
	Rationale string
	Matcher   Matcher
}

// Matcher is the interface for rule matchers (regex, keyword, etc).
type Matcher interface {
	Match(text string) []Span
}

// Span represents a matched region in the input text.
type Span struct {
	Start int    `json:"start"`
	End   int    `json:"end"`
	Text  string `json:"text,omitempty"`
}

// Label represents a classification result.
type Label struct {
	Path     string `json:"path"`
	Severity string `json:"severity"`
}

// Evidence represents the proof for a classification.
type Evidence struct {
	Path        string `json:"path"`
	RuleID      string `json:"rule_id"`
	Rationale   string `json:"rationale"`
	Spans       []Span `json:"spans"`
	PackID      string `json:"pack_id"`
	PackVersion string `json:"pack_version"`
}

// Result is the classification result.
type Result struct {
	Labels   []Label   `json:"labels"`
	Evidence []Evidence `json:"evidence"`
}

// New creates a new Engine.
func New() *Engine {
	return &Engine{}
}

// LoadPack loads a policy pack into the engine.
func (e *Engine) LoadPack(pack Pack) {
	e.packs = append(e.packs, pack)
}

// Classify classifies the given text and returns labels with evidence.
func (e *Engine) Classify(ctx context.Context, text string) (*Result, error) {
	// TODO: implement actual classification
	return &Result{
		Labels:   []Label{},
		Evidence: []Evidence{},
	}, nil
}
