package engine

import (
	"testing"
)

func TestRegexMatcher(t *testing.T) {
	tests := []struct {
		name          string
		pattern       string
		caseSensitive bool
		text          string
		wantMatches   int
	}{
		{
			name:          "simple match",
			pattern:       `\btest\b`,
			caseSensitive: false,
			text:          "this is a test",
			wantMatches:   1,
		},
		{
			name:          "case insensitive",
			pattern:       `test`,
			caseSensitive: false,
			text:          "TEST test TeSt",
			wantMatches:   3,
		},
		{
			name:          "case sensitive",
			pattern:       `test`,
			caseSensitive: true,
			text:          "TEST test TeSt",
			wantMatches:   1,
		},
		{
			name:          "no match",
			pattern:       `xyz`,
			caseSensitive: false,
			text:          "abc def",
			wantMatches:   0,
		},
		{
			name:          "discount pattern",
			pattern:       `\d+%\s*(off|discount)`,
			caseSensitive: false,
			text:          "Get 50% off and 25% discount!",
			wantMatches:   2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m, err := NewRegexMatcher(tt.pattern, tt.caseSensitive)
			if err != nil {
				t.Fatalf("NewRegexMatcher failed: %v", err)
			}

			spans := m.Match(tt.text)
			if len(spans) != tt.wantMatches {
				t.Errorf("Expected %d matches, got %d", tt.wantMatches, len(spans))
			}
		})
	}
}

func TestRegexMatcher_UnicodeOffsets(t *testing.T) {
	m, _ := NewRegexMatcher(`hello`, false)

	// Text: "Привет hello мир" (Cyrillic + Latin + Cyrillic)
	text := "Привет hello мир"
	spans := m.Match(text)

	if len(spans) != 1 {
		t.Fatalf("Expected 1 match, got %d", len(spans))
	}

	// "Привет " = 7 codepoints (6 Cyrillic + 1 space)
	// "hello" = 5 codepoints
	if spans[0].Start != 7 {
		t.Errorf("Expected start 7, got %d", spans[0].Start)
	}
	if spans[0].End != 12 {
		t.Errorf("Expected end 12, got %d", spans[0].End)
	}
}

func TestKeywordTokenMatcher(t *testing.T) {
	tests := []struct {
		name          string
		keywords      []string
		caseSensitive bool
		text          string
		wantMatches   int
	}{
		{
			name:          "single keyword",
			keywords:      []string{"spam"},
			caseSensitive: false,
			text:          "this is spam content",
			wantMatches:   1,
		},
		{
			name:          "multiple keywords",
			keywords:      []string{"buy", "now"},
			caseSensitive: false,
			text:          "buy this product now",
			wantMatches:   2,
		},
		{
			name:          "case insensitive",
			keywords:      []string{"test"},
			caseSensitive: false,
			text:          "TEST test TeSt",
			wantMatches:   3,
		},
		{
			name:          "case sensitive",
			keywords:      []string{"test"},
			caseSensitive: true,
			text:          "TEST test TeSt",
			wantMatches:   1,
		},
		{
			name:          "partial word no match",
			keywords:      []string{"test"},
			caseSensitive: false,
			text:          "testing tested",
			wantMatches:   0,
		},
		{
			name:          "no match",
			keywords:      []string{"xyz"},
			caseSensitive: false,
			text:          "abc def",
			wantMatches:   0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := NewKeywordTokenMatcher(tt.keywords, tt.caseSensitive)
			spans := m.Match(tt.text)
			if len(spans) != tt.wantMatches {
				t.Errorf("Expected %d matches, got %d", tt.wantMatches, len(spans))
			}
		})
	}
}

func TestKeywordSubstringMatcher(t *testing.T) {
	tests := []struct {
		name          string
		keywords      []string
		caseSensitive bool
		text          string
		wantMatches   int
	}{
		{
			name:          "substring match",
			keywords:      []string{"test"},
			caseSensitive: false,
			text:          "testing tested",
			wantMatches:   2,
		},
		{
			name:          "phrase match",
			keywords:      []string{"buy now"},
			caseSensitive: false,
			text:          "please buy now and buy now again",
			wantMatches:   2,
		},
		{
			name:          "case insensitive",
			keywords:      []string{"hello"},
			caseSensitive: false,
			text:          "HELLO hello HeLLo",
			wantMatches:   3,
		},
		{
			name:          "case sensitive",
			keywords:      []string{"hello"},
			caseSensitive: true,
			text:          "HELLO hello HeLLo",
			wantMatches:   1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := NewKeywordSubstringMatcher(tt.keywords, tt.caseSensitive)
			spans := m.Match(tt.text)
			if len(spans) != tt.wantMatches {
				t.Errorf("Expected %d matches, got %d", tt.wantMatches, len(spans))
			}
		})
	}
}

func TestTokenize(t *testing.T) {
	tests := []struct {
		text  string
		count int
	}{
		{"hello world", 2},
		{"hello, world!", 2},
		{"test-word", 1}, // hyphenated words are single tokens
		{"hello   world", 2},
		{"", 0},
		{"   ", 0},
		{"one", 1},
	}

	for _, tt := range tests {
		tokens := tokenize(tt.text)
		if len(tokens) != tt.count {
			t.Errorf("tokenize(%q): expected %d tokens, got %d", tt.text, tt.count, len(tokens))
		}
	}
}

func BenchmarkRegexMatcher(b *testing.B) {
	m, _ := NewRegexMatcher(`\b\d+%\s*(off|discount)\b`, false)
	text := "Get 50% off today! Also 25% discount on all items. Special 10% off for members."

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m.Match(text)
	}
}

func BenchmarkKeywordTokenMatcher(b *testing.B) {
	keywords := []string{"buy", "now", "free", "offer", "discount", "sale", "limited", "exclusive"}
	m := NewKeywordTokenMatcher(keywords, false)
	text := "Buy now and get free shipping! Limited time offer with exclusive discount. Sale ends soon."

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m.Match(text)
	}
}

func BenchmarkKeywordSubstringMatcher(b *testing.B) {
	keywords := []string{"buy now", "free shipping", "limited time", "special offer"}
	m := NewKeywordSubstringMatcher(keywords, false)
	text := "Buy now and get free shipping! Limited time offer with exclusive discount. Special offer ends soon."

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m.Match(text)
	}
}
