// Package schema defines the data structures for policy packs.
package schema

import "time"

// Severity levels for classification results.
const (
	SeverityInfo     = "info"
	SeverityLow      = "low"
	SeverityMedium   = "medium"
	SeverityHigh     = "high"
	SeverityCritical = "critical"
)

// ValidSeverities is the list of valid severity values.
var ValidSeverities = []string{
	SeverityInfo,
	SeverityLow,
	SeverityMedium,
	SeverityHigh,
	SeverityCritical,
}

// RuleType defines the type of matcher for a rule.
const (
	RuleTypeRegex             = "regex"
	RuleTypeKeywordToken      = "keyword_token"
	RuleTypeKeywordSubstring  = "keyword_substring"
)

// PackYAML is the YAML source format for a policy pack.
type PackYAML struct {
	ID               string     `yaml:"id" json:"id"`
	Name             string     `yaml:"name" json:"name"`
	Description      string     `yaml:"description,omitempty" json:"description,omitempty"`
	Version          string     `yaml:"version" json:"version"`
	SchemaVersion    string     `yaml:"schema_version" json:"schema_version"`
	EngineMinVersion string     `yaml:"engine_min_version,omitempty" json:"engine_min_version,omitempty"`
	Channel          string     `yaml:"channel,omitempty" json:"channel,omitempty"`
	Taxonomy         []string   `yaml:"taxonomy,omitempty" json:"taxonomy,omitempty"`
	Rules            []RuleYAML `yaml:"rules" json:"rules"`
}

// RuleYAML is the YAML source format for a rule.
type RuleYAML struct {
	ID          string   `yaml:"id" json:"id"`
	Path        string   `yaml:"path" json:"path"`
	Severity    string   `yaml:"severity" json:"severity"`
	Rationale   string   `yaml:"rationale" json:"rationale"`
	Type        string   `yaml:"type" json:"type"`
	Pattern     string   `yaml:"pattern,omitempty" json:"pattern,omitempty"`
	Keywords    []string `yaml:"keywords,omitempty" json:"keywords,omitempty"`
	CaseSensitive bool   `yaml:"case_sensitive,omitempty" json:"case_sensitive,omitempty"`
	Enabled     *bool    `yaml:"enabled,omitempty" json:"enabled,omitempty"`
}

// Manifest is the compiled pack manifest.
type Manifest struct {
	PackID           string    `json:"pack_id"`
	Name             string    `json:"name"`
	Description      string    `json:"description,omitempty"`
	Version          string    `json:"version"`
	SchemaVersion    string    `json:"schema_version"`
	EngineMinVersion string    `json:"engine_min_version"`
	Channel          string    `json:"channel"`
	CreatedAt        time.Time `json:"created_at"`
	PackHash         string    `json:"pack_hash"`
	RuleCount        int       `json:"rule_count"`
}

// CompiledRule is the canonical JSON format for a rule.
type CompiledRule struct {
	ID            string   `json:"id"`
	Path          string   `json:"path"`
	Severity      string   `json:"severity"`
	Rationale     string   `json:"rationale"`
	Type          string   `json:"type"`
	Pattern       string   `json:"pattern,omitempty"`
	Keywords      []string `json:"keywords,omitempty"`
	CaseSensitive bool     `json:"case_sensitive"`
	RuleHash      string   `json:"rule_hash"`
}

// CompiledPack is the canonical JSON format for a compiled pack.
type CompiledPack struct {
	Manifest Manifest       `json:"manifest"`
	Taxonomy []string       `json:"taxonomy"`
	Rules    []CompiledRule `json:"rules"`
}

// IsValidSeverity checks if the severity value is valid.
func IsValidSeverity(s string) bool {
	for _, v := range ValidSeverities {
		if v == s {
			return true
		}
	}
	return false
}

// IsValidRuleType checks if the rule type is valid.
func IsValidRuleType(t string) bool {
	return t == RuleTypeRegex || t == RuleTypeKeywordToken || t == RuleTypeKeywordSubstring
}
