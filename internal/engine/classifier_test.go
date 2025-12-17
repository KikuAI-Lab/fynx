package engine

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/fynx-ai/fynx/pkg/schema"
)

func TestClassifier_BasicClassification(t *testing.T) {
	c := NewClassifier("test-1.0")

	pack := &schema.CompiledPack{
		Manifest: schema.Manifest{
			PackID:  "test-pack",
			Version: "1.0.0",
		},
		Rules: []schema.CompiledRule{
			{
				ID:        "test-001",
				Path:      "spam.promotional",
				Severity:  "high",
				Rationale: "Contains spam keyword",
				Type:      "keyword_token",
				Keywords:  []string{"buy", "now"},
			},
		},
	}

	if err := c.LoadPack(pack); err != nil {
		t.Fatalf("LoadPack failed: %v", err)
	}

	result, err := c.Classify(context.Background(), &ClassifyRequest{
		Text: "Please buy this product now!",
	})
	if err != nil {
		t.Fatalf("Classify failed: %v", err)
	}

	if len(result.Labels) != 1 {
		t.Errorf("Expected 1 label, got %d", len(result.Labels))
	}
	if result.Labels[0].Path != "spam.promotional" {
		t.Errorf("Expected path spam.promotional, got %s", result.Labels[0].Path)
	}
	if len(result.Evidence) != 1 {
		t.Errorf("Expected 1 evidence, got %d", len(result.Evidence))
	}
}

func TestClassifier_RegexMatching(t *testing.T) {
	c := NewClassifier("test-1.0")

	pack := &schema.CompiledPack{
		Manifest: schema.Manifest{
			PackID:  "test-pack",
			Version: "1.0.0",
		},
		Rules: []schema.CompiledRule{
			{
				ID:        "test-001",
				Path:      "spam.discount",
				Severity:  "medium",
				Rationale: "Contains discount pattern",
				Type:      "regex",
				Pattern:   `\d+%\s*off`,
			},
		},
	}

	if err := c.LoadPack(pack); err != nil {
		t.Fatalf("LoadPack failed: %v", err)
	}

	result, err := c.Classify(context.Background(), &ClassifyRequest{
		Text: "Get 50% off today only!",
	})
	if err != nil {
		t.Fatalf("Classify failed: %v", err)
	}

	if len(result.Labels) != 1 {
		t.Errorf("Expected 1 label, got %d", len(result.Labels))
	}
}

func TestClassifier_MultiLabel(t *testing.T) {
	c := NewClassifier("test-1.0")

	pack := &schema.CompiledPack{
		Manifest: schema.Manifest{
			PackID:  "test-pack",
			Version: "1.0.0",
		},
		Rules: []schema.CompiledRule{
			{
				ID:        "test-001",
				Path:      "spam.promotional",
				Severity:  "high",
				Rationale: "Spam keyword",
				Type:      "keyword_token",
				Keywords:  []string{"buy"},
			},
			{
				ID:        "test-002",
				Path:      "quality.low",
				Severity:  "low",
				Rationale: "Short content",
				Type:      "keyword_token",
				Keywords:  []string{"now"},
			},
		},
	}

	if err := c.LoadPack(pack); err != nil {
		t.Fatalf("LoadPack failed: %v", err)
	}

	result, err := c.Classify(context.Background(), &ClassifyRequest{
		Text: "buy now",
	})
	if err != nil {
		t.Fatalf("Classify failed: %v", err)
	}

	if len(result.Labels) != 2 {
		t.Errorf("Expected 2 labels, got %d", len(result.Labels))
	}
}

func TestClassifier_DeterministicOutput(t *testing.T) {
	c := NewClassifier("test-1.0")

	pack := &schema.CompiledPack{
		Manifest: schema.Manifest{
			PackID:  "test-pack",
			Version: "1.0.0",
		},
		Rules: []schema.CompiledRule{
			{
				ID:        "z-rule",
				Path:      "category.z",
				Severity:  "low",
				Rationale: "Z rule",
				Type:      "keyword_token",
				Keywords:  []string{"test"},
			},
			{
				ID:        "a-rule",
				Path:      "category.a",
				Severity:  "high",
				Rationale: "A rule",
				Type:      "keyword_token",
				Keywords:  []string{"test"},
			},
			{
				ID:        "m-rule",
				Path:      "category.m",
				Severity:  "medium",
				Rationale: "M rule",
				Type:      "keyword_token",
				Keywords:  []string{"test"},
			},
		},
	}

	if err := c.LoadPack(pack); err != nil {
		t.Fatalf("LoadPack failed: %v", err)
	}

	// Run classification multiple times and verify deterministic output
	var firstJSON []byte
	for i := 0; i < 10; i++ {
		result, err := c.Classify(context.Background(), &ClassifyRequest{
			Text: "this is a test",
		})
		if err != nil {
			t.Fatalf("Classify failed: %v", err)
		}

		resultJSON, _ := json.Marshal(result)
		if i == 0 {
			firstJSON = resultJSON
		} else if string(resultJSON) != string(firstJSON) {
			t.Errorf("Non-deterministic output on iteration %d:\nFirst: %s\nGot: %s", i, firstJSON, resultJSON)
		}
	}

	// Verify label ordering (should be sorted by path)
	result, _ := c.Classify(context.Background(), &ClassifyRequest{Text: "test"})
	if result.Labels[0].Path != "category.a" {
		t.Errorf("Expected first label to be category.a, got %s", result.Labels[0].Path)
	}
	if result.Labels[1].Path != "category.m" {
		t.Errorf("Expected second label to be category.m, got %s", result.Labels[1].Path)
	}
	if result.Labels[2].Path != "category.z" {
		t.Errorf("Expected third label to be category.z, got %s", result.Labels[2].Path)
	}
}

func TestClassifier_SpanOffsets(t *testing.T) {
	c := NewClassifier("test-1.0")

	pack := &schema.CompiledPack{
		Manifest: schema.Manifest{
			PackID:  "test-pack",
			Version: "1.0.0",
		},
		Rules: []schema.CompiledRule{
			{
				ID:        "test-001",
				Path:      "test",
				Severity:  "low",
				Rationale: "Test",
				Type:      "keyword_token",
				Keywords:  []string{"hello"},
			},
		},
	}

	if err := c.LoadPack(pack); err != nil {
		t.Fatalf("LoadPack failed: %v", err)
	}

	// Test with Unicode text
	result, err := c.Classify(context.Background(), &ClassifyRequest{
		Text:               "Привет hello мир",
		IncludeMatchedText: true,
	})
	if err != nil {
		t.Fatalf("Classify failed: %v", err)
	}

	if len(result.Evidence) != 1 {
		t.Fatalf("Expected 1 evidence, got %d", len(result.Evidence))
	}

	span := result.Evidence[0].Spans[0]
	// "Привет " is 7 codepoints, "hello" starts at 7 and ends at 12
	if span.Start != 7 {
		t.Errorf("Expected span start 7, got %d", span.Start)
	}
	if span.End != 12 {
		t.Errorf("Expected span end 12, got %d", span.End)
	}
	if span.Text != "hello" {
		t.Errorf("Expected matched text 'hello', got '%s'", span.Text)
	}
}

func TestClassifier_NoMatch(t *testing.T) {
	c := NewClassifier("test-1.0")

	pack := &schema.CompiledPack{
		Manifest: schema.Manifest{
			PackID:  "test-pack",
			Version: "1.0.0",
		},
		Rules: []schema.CompiledRule{
			{
				ID:        "test-001",
				Path:      "spam",
				Severity:  "high",
				Rationale: "Test",
				Type:      "keyword_token",
				Keywords:  []string{"spam", "scam"},
			},
		},
	}

	if err := c.LoadPack(pack); err != nil {
		t.Fatalf("LoadPack failed: %v", err)
	}

	result, err := c.Classify(context.Background(), &ClassifyRequest{
		Text: "This is a perfectly normal review.",
	})
	if err != nil {
		t.Fatalf("Classify failed: %v", err)
	}

	if len(result.Labels) != 0 {
		t.Errorf("Expected 0 labels, got %d", len(result.Labels))
	}
	if len(result.Evidence) != 0 {
		t.Errorf("Expected 0 evidence, got %d", len(result.Evidence))
	}
}

func TestClassifier_SeverityAggregation(t *testing.T) {
	c := NewClassifier("test-1.0")

	pack := &schema.CompiledPack{
		Manifest: schema.Manifest{
			PackID:  "test-pack",
			Version: "1.0.0",
		},
		Rules: []schema.CompiledRule{
			{
				ID:        "test-001",
				Path:      "spam",
				Severity:  "low",
				Rationale: "Low severity",
				Type:      "keyword_token",
				Keywords:  []string{"test"},
			},
			{
				ID:        "test-002",
				Path:      "spam",
				Severity:  "high",
				Rationale: "High severity",
				Type:      "keyword_token",
				Keywords:  []string{"word"},
			},
		},
	}

	if err := c.LoadPack(pack); err != nil {
		t.Fatalf("LoadPack failed: %v", err)
	}

	result, err := c.Classify(context.Background(), &ClassifyRequest{
		Text: "test word",
	})
	if err != nil {
		t.Fatalf("Classify failed: %v", err)
	}

	// Should have 1 label with highest severity
	if len(result.Labels) != 1 {
		t.Fatalf("Expected 1 label, got %d", len(result.Labels))
	}
	if result.Labels[0].Severity != "high" {
		t.Errorf("Expected severity 'high', got '%s'", result.Labels[0].Severity)
	}
	// Should have 2 evidence entries
	if len(result.Evidence) != 2 {
		t.Errorf("Expected 2 evidence entries, got %d", len(result.Evidence))
	}
}
