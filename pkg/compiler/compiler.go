// Package compiler converts YAML policy packs to compiled .fynxpack format.
package compiler

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/fynx-ai/fynx/pkg/schema"
	"gopkg.in/yaml.v3"
)

const (
	CurrentSchemaVersion = "1.0"
	DefaultChannel       = "stable"
)

// Compiler compiles YAML packs to .fynxpack format.
type Compiler struct {
	privateKey ed25519.PrivateKey
}

// New creates a new compiler with the given signing key.
func New(privateKey ed25519.PrivateKey) *Compiler {
	return &Compiler{privateKey: privateKey}
}

// CompileFile compiles a YAML pack file to CompiledPack.
func (c *Compiler) CompileFile(path string) (*schema.CompiledPack, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading pack file: %w", err)
	}
	return c.Compile(data)
}

// Compile compiles YAML data to CompiledPack.
func (c *Compiler) Compile(yamlData []byte) (*schema.CompiledPack, error) {
	var pack schema.PackYAML
	if err := yaml.Unmarshal(yamlData, &pack); err != nil {
		return nil, fmt.Errorf("parsing YAML: %w", err)
	}

	if err := c.validate(&pack); err != nil {
		return nil, fmt.Errorf("validation: %w", err)
	}

	compiled := c.compile(&pack)
	return compiled, nil
}

func (c *Compiler) validate(pack *schema.PackYAML) error {
	if pack.ID == "" {
		return fmt.Errorf("pack id is required")
	}
	if pack.Version == "" {
		return fmt.Errorf("pack version is required")
	}
	if len(pack.Rules) == 0 {
		return fmt.Errorf("pack must have at least one rule")
	}

	ruleIDs := make(map[string]bool)
	for i, rule := range pack.Rules {
		if rule.ID == "" {
			return fmt.Errorf("rule %d: id is required", i)
		}
		if ruleIDs[rule.ID] {
			return fmt.Errorf("rule %d: duplicate id %q", i, rule.ID)
		}
		ruleIDs[rule.ID] = true

		if rule.Path == "" {
			return fmt.Errorf("rule %s: path is required", rule.ID)
		}
		if !schema.IsValidSeverity(rule.Severity) {
			return fmt.Errorf("rule %s: invalid severity %q", rule.ID, rule.Severity)
		}
		if !schema.IsValidRuleType(rule.Type) {
			return fmt.Errorf("rule %s: invalid type %q", rule.ID, rule.Type)
		}

		if rule.Type == schema.RuleTypeRegex {
			if rule.Pattern == "" {
				return fmt.Errorf("rule %s: pattern is required for regex type", rule.ID)
			}
			if _, err := regexp.Compile(rule.Pattern); err != nil {
				return fmt.Errorf("rule %s: invalid regex pattern: %w", rule.ID, err)
			}
		} else {
			if len(rule.Keywords) == 0 {
				return fmt.Errorf("rule %s: keywords are required for keyword type", rule.ID)
			}
		}
	}

	return nil
}

func (c *Compiler) compile(pack *schema.PackYAML) *schema.CompiledPack {
	rules := make([]schema.CompiledRule, 0, len(pack.Rules))

	for _, r := range pack.Rules {
		if r.Enabled != nil && !*r.Enabled {
			continue
		}

		compiled := schema.CompiledRule{
			ID:            r.ID,
			Path:          r.Path,
			Severity:      r.Severity,
			Rationale:     r.Rationale,
			Type:          r.Type,
			Pattern:       r.Pattern,
			Keywords:      r.Keywords,
			CaseSensitive: r.CaseSensitive,
		}

		// Sort keywords for determinism
		if len(compiled.Keywords) > 0 {
			sort.Strings(compiled.Keywords)
		}

		// Compute rule hash
		compiled.RuleHash = c.computeRuleHash(&compiled)
		rules = append(rules, compiled)
	}

	// Sort rules by ID for determinism
	sort.Slice(rules, func(i, j int) bool {
		return rules[i].ID < rules[j].ID
	})

	// Build taxonomy from rules if not provided
	taxonomy := pack.Taxonomy
	if len(taxonomy) == 0 {
		taxonomy = c.extractTaxonomy(rules)
	}

	schemaVersion := pack.SchemaVersion
	if schemaVersion == "" {
		schemaVersion = CurrentSchemaVersion
	}

	channel := pack.Channel
	if channel == "" {
		channel = DefaultChannel
	}

	compiled := &schema.CompiledPack{
		Manifest: schema.Manifest{
			PackID:           pack.ID,
			Name:             pack.Name,
			Description:      pack.Description,
			Version:          pack.Version,
			SchemaVersion:    schemaVersion,
			EngineMinVersion: pack.EngineMinVersion,
			Channel:          channel,
			CreatedAt:        time.Now().UTC(),
			RuleCount:        len(rules),
		},
		Taxonomy: taxonomy,
		Rules:    rules,
	}

	// Compute pack hash
	compiled.Manifest.PackHash = c.computePackHash(compiled)

	return compiled
}

func (c *Compiler) computeRuleHash(rule *schema.CompiledRule) string {
	// Create deterministic JSON for hashing (exclude RuleHash itself)
	data := map[string]any{
		"id":             rule.ID,
		"path":           rule.Path,
		"severity":       rule.Severity,
		"rationale":      rule.Rationale,
		"type":           rule.Type,
		"pattern":        rule.Pattern,
		"keywords":       rule.Keywords,
		"case_sensitive": rule.CaseSensitive,
	}
	jsonBytes, _ := json.Marshal(data)
	hash := sha256.Sum256(jsonBytes)
	return hex.EncodeToString(hash[:])
}

func (c *Compiler) computePackHash(pack *schema.CompiledPack) string {
	// Hash only immutable content using a struct for deterministic JSON
	// Exclude: PackHash (computed), CreatedAt (timestamp), RuleCount (derived)
	type hashInput struct {
		PackID        string               `json:"pack_id"`
		Name          string               `json:"name"`
		Description   string               `json:"description"`
		Version       string               `json:"version"`
		SchemaVersion string               `json:"schema_version"`
		Taxonomy      []string             `json:"taxonomy"`
		Rules         []schema.CompiledRule `json:"rules"`
	}
	data := hashInput{
		PackID:        pack.Manifest.PackID,
		Name:          pack.Manifest.Name,
		Description:   pack.Manifest.Description,
		Version:       pack.Manifest.Version,
		SchemaVersion: pack.Manifest.SchemaVersion,
		Taxonomy:      pack.Taxonomy,
		Rules:         pack.Rules,
	}
	jsonBytes, _ := json.Marshal(data)
	hash := sha256.Sum256(jsonBytes)
	return hex.EncodeToString(hash[:])
}

func (c *Compiler) extractTaxonomy(rules []schema.CompiledRule) []string {
	paths := make(map[string]bool)
	for _, r := range rules {
		// Add all path prefixes
		parts := strings.Split(r.Path, ".")
		for i := range parts {
			prefix := strings.Join(parts[:i+1], ".")
			paths[prefix] = true
		}
	}

	taxonomy := make([]string, 0, len(paths))
	for p := range paths {
		taxonomy = append(taxonomy, p)
	}
	sort.Strings(taxonomy)
	return taxonomy
}

// Sign signs the compiled pack and returns the signature.
func (c *Compiler) Sign(pack *schema.CompiledPack) ([]byte, error) {
	if c.privateKey == nil {
		return nil, fmt.Errorf("no private key configured")
	}
	hashBytes, _ := hex.DecodeString(pack.Manifest.PackHash)
	signature := ed25519.Sign(c.privateKey, hashBytes)
	return signature, nil
}

// WritePackFile writes a compiled pack to a .fynxpack file.
func (c *Compiler) WritePackFile(pack *schema.CompiledPack, outputPath string) error {
	// Create output directory if needed
	if err := os.MkdirAll(filepath.Dir(outputPath), 0755); err != nil {
		return fmt.Errorf("creating output directory: %w", err)
	}

	// Marshal to canonical JSON
	packJSON, err := json.MarshalIndent(pack, "", "  ")
	if err != nil {
		return fmt.Errorf("marshaling pack: %w", err)
	}

	// Sign the pack
	signature, err := c.Sign(pack)
	if err != nil {
		return fmt.Errorf("signing pack: %w", err)
	}

	// Write pack.json
	if err := os.WriteFile(outputPath+".json", packJSON, 0644); err != nil {
		return fmt.Errorf("writing pack JSON: %w", err)
	}

	// Write signature
	if err := os.WriteFile(outputPath+".sig", signature, 0644); err != nil {
		return fmt.Errorf("writing signature: %w", err)
	}

	return nil
}
