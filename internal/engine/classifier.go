package engine

import (
	"context"
	"fmt"
	"sort"
	"sync"

	"github.com/fynx-ai/fynx/pkg/schema"
)

// severityOrder defines the sort order for severities (higher = more severe).
var severityOrder = map[string]int{
	schema.SeverityInfo:     0,
	schema.SeverityLow:      1,
	schema.SeverityMedium:   2,
	schema.SeverityHigh:     3,
	schema.SeverityCritical: 4,
}

// Classifier is the main classification engine.
type Classifier struct {
	mu       sync.RWMutex
	packs    []*LoadedPack
	version  string
}

// LoadedPack is a policy pack loaded into the engine.
type LoadedPack struct {
	ID      string
	Version string
	Rules   []*CompiledRule
}

// CompiledRule is a rule ready for matching.
type CompiledRule struct {
	ID        string
	Path      string
	Severity  string
	Rationale string
	Matcher   Matcher
	PackID    string
	PackVersion string
}

// ClassifyRequest is the input for classification.
type ClassifyRequest struct {
	Text              string
	IncludeMatchedText bool
	RequestID         string
}

// ClassifyResponse is the classification result.
type ClassifyResponse struct {
	Labels   []Label    `json:"labels"`
	Evidence []Evidence `json:"evidence"`
	Meta     Meta       `json:"meta"`
}

// Meta contains metadata about the classification.
type Meta struct {
	EngineVersion string   `json:"engine_version"`
	PackVersions  []string `json:"pack_versions"`
	TraceID       string   `json:"trace_id,omitempty"`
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

// Matcher is the interface for rule matchers (regex, keyword, etc).
type Matcher interface {
	Match(text string) []Span
}

// NewClassifier creates a new classifier.
func NewClassifier(version string) *Classifier {
	return &Classifier{
		version: version,
		packs:   make([]*LoadedPack, 0),
	}
}

// LoadPack loads a compiled pack into the classifier.
func (c *Classifier) LoadPack(pack *schema.CompiledPack) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	rules := make([]*CompiledRule, 0, len(pack.Rules))
	for _, r := range pack.Rules {
		matcher, err := c.createMatcher(r)
		if err != nil {
			return fmt.Errorf("creating matcher for rule %s: %w", r.ID, err)
		}
		rules = append(rules, &CompiledRule{
			ID:          r.ID,
			Path:        r.Path,
			Severity:    r.Severity,
			Rationale:   r.Rationale,
			Matcher:     matcher,
			PackID:      pack.Manifest.PackID,
			PackVersion: pack.Manifest.Version,
		})
	}

	// Sort rules by ID for determinism
	sort.Slice(rules, func(i, j int) bool {
		return rules[i].ID < rules[j].ID
	})

	loaded := &LoadedPack{
		ID:      pack.Manifest.PackID,
		Version: pack.Manifest.Version,
		Rules:   rules,
	}

	// Remove existing version of this pack
	newPacks := make([]*LoadedPack, 0, len(c.packs))
	for _, p := range c.packs {
		if p.ID != loaded.ID {
			newPacks = append(newPacks, p)
		}
	}
	newPacks = append(newPacks, loaded)

	// Sort packs by ID for determinism
	sort.Slice(newPacks, func(i, j int) bool {
		return newPacks[i].ID < newPacks[j].ID
	})

	c.packs = newPacks
	return nil
}

func (c *Classifier) createMatcher(rule schema.CompiledRule) (Matcher, error) {
	switch rule.Type {
	case schema.RuleTypeRegex:
		return NewRegexMatcher(rule.Pattern, rule.CaseSensitive)
	case schema.RuleTypeKeywordToken:
		return NewKeywordTokenMatcher(rule.Keywords, rule.CaseSensitive), nil
	case schema.RuleTypeKeywordSubstring:
		return NewKeywordSubstringMatcher(rule.Keywords, rule.CaseSensitive), nil
	default:
		return nil, fmt.Errorf("unknown rule type: %s", rule.Type)
	}
}

// Classify classifies text and returns labels with evidence.
func (c *Classifier) Classify(ctx context.Context, req *ClassifyRequest) (*ClassifyResponse, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	allEvidence := make([]Evidence, 0)
	labelMap := make(map[string]*Label)

	// Process all packs
	for _, pack := range c.packs {
		for _, rule := range pack.Rules {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			default:
			}

			spans := rule.Matcher.Match(req.Text)
			if len(spans) == 0 {
				continue
			}

			// Don't include matched text unless requested
			if !req.IncludeMatchedText {
				for i := range spans {
					spans[i].Text = ""
				}
			}

			evidence := Evidence{
				Path:        rule.Path,
				RuleID:      rule.ID,
				Rationale:   rule.Rationale,
				Spans:       spans,
				PackID:      rule.PackID,
				PackVersion: rule.PackVersion,
			}
			allEvidence = append(allEvidence, evidence)

			// Update or create label
			key := rule.Path
			if existing, ok := labelMap[key]; ok {
				// Keep higher severity
				if severityOrder[rule.Severity] > severityOrder[existing.Severity] {
					existing.Severity = rule.Severity
				}
			} else {
				labelMap[key] = &Label{
					Path:     rule.Path,
					Severity: rule.Severity,
				}
			}
		}
	}

	// Convert label map to sorted slice
	labels := make([]Label, 0, len(labelMap))
	for _, l := range labelMap {
		labels = append(labels, *l)
	}

	// Sort labels: path asc, then severity desc
	sort.Slice(labels, func(i, j int) bool {
		if labels[i].Path != labels[j].Path {
			return labels[i].Path < labels[j].Path
		}
		return severityOrder[labels[i].Severity] > severityOrder[labels[j].Severity]
	})

	// Sort evidence: path asc, rule_id asc, span start asc
	sort.Slice(allEvidence, func(i, j int) bool {
		if allEvidence[i].Path != allEvidence[j].Path {
			return allEvidence[i].Path < allEvidence[j].Path
		}
		if allEvidence[i].RuleID != allEvidence[j].RuleID {
			return allEvidence[i].RuleID < allEvidence[j].RuleID
		}
		if len(allEvidence[i].Spans) > 0 && len(allEvidence[j].Spans) > 0 {
			return allEvidence[i].Spans[0].Start < allEvidence[j].Spans[0].Start
		}
		return false
	})

	// Build pack versions list
	packVersions := make([]string, 0, len(c.packs))
	for _, p := range c.packs {
		packVersions = append(packVersions, fmt.Sprintf("%s@%s", p.ID, p.Version))
	}

	return &ClassifyResponse{
		Labels:   labels,
		Evidence: allEvidence,
		Meta: Meta{
			EngineVersion: c.version,
			PackVersions:  packVersions,
			TraceID:       req.RequestID,
		},
	}, nil
}

// PackVersions returns the list of loaded pack versions.
func (c *Classifier) PackVersions() []string {
	c.mu.RLock()
	defer c.mu.RUnlock()

	versions := make([]string, 0, len(c.packs))
	for _, p := range c.packs {
		versions = append(versions, fmt.Sprintf("%s@%s", p.ID, p.Version))
	}
	return versions
}

// PackInfo contains information about a loaded pack.
type PackInfo struct {
	ID            string
	Name          string
	Description   string
	Version       string
	SchemaVersion string
	Channel       string
	Taxonomy      []string
	Rules         []RuleInfo
}

// RuleInfo contains information about a rule.
type RuleInfo struct {
	ID        string
	Path      string
	Severity  string
	Rationale string
	Type      string
}

// GetPacks returns information about all loaded packs.
func (c *Classifier) GetPacks() []PackInfo {
	c.mu.RLock()
	defer c.mu.RUnlock()

	infos := make([]PackInfo, 0, len(c.packs))
	for _, p := range c.packs {
		info := PackInfo{
			ID:      p.ID,
			Version: p.Version,
			Rules:   make([]RuleInfo, 0, len(p.Rules)),
		}
		for _, r := range p.Rules {
			info.Rules = append(info.Rules, RuleInfo{
				ID:        r.ID,
				Path:      r.Path,
				Severity:  r.Severity,
				Rationale: r.Rationale,
			})
		}
		infos = append(infos, info)
	}
	return infos
}

// GetPack returns information about a specific pack.
func (c *Classifier) GetPack(packID string) *PackInfo {
	c.mu.RLock()
	defer c.mu.RUnlock()

	for _, p := range c.packs {
		if p.ID == packID {
			info := &PackInfo{
				ID:      p.ID,
				Version: p.Version,
				Rules:   make([]RuleInfo, 0, len(p.Rules)),
			}
			for _, r := range p.Rules {
				info.Rules = append(info.Rules, RuleInfo{
					ID:        r.ID,
					Path:      r.Path,
					Severity:  r.Severity,
					Rationale: r.Rationale,
				})
			}
			return info
		}
	}
	return nil
}
