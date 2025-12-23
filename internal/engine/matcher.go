package engine

import (
	"regexp"
	"strings"
	"unicode/utf8"
)

// RegexMatcher matches text using RE2 regular expressions.
type RegexMatcher struct {
	pattern *regexp.Regexp
}

// NewRegexMatcher creates a new regex matcher.
func NewRegexMatcher(pattern string, caseSensitive bool) (*RegexMatcher, error) {
	if !caseSensitive {
		pattern = "(?i)" + pattern
	}
	re, err := regexp.Compile(pattern)
	if err != nil {
		return nil, err
	}
	return &RegexMatcher{pattern: re}, nil
}

// Match returns all matches as spans with Unicode codepoint offsets.
func (m *RegexMatcher) Match(text string) []Span {
	matches := m.pattern.FindAllStringIndex(text, -1)
	if len(matches) == 0 {
		return nil
	}

	spans := make([]Span, 0, len(matches))
	lastByteOffset := 0
	lastCPOffset := 0

	for _, match := range matches {
		// Calculate gap between last match and current match start
		// optimizing by counting runes only in the gap
		gapCP := utf8.RuneCountInString(text[lastByteOffset:match[0]])
		startCP := lastCPOffset + gapCP

		matchText := text[match[0]:match[1]]
		matchCP := utf8.RuneCountInString(matchText)
		endCP := startCP + matchCP

		spans = append(spans, Span{
			Start: startCP,
			End:   endCP,
			Text:  matchText,
		})

		lastByteOffset = match[1]
		lastCPOffset = endCP
	}
	return spans
}

// KeywordTokenMatcher matches whole tokens (words).
type KeywordTokenMatcher struct {
	keywords      map[string]bool
	caseSensitive bool
}

// NewKeywordTokenMatcher creates a new token-based keyword matcher.
func NewKeywordTokenMatcher(keywords []string, caseSensitive bool) *KeywordTokenMatcher {
	m := &KeywordTokenMatcher{
		keywords:      make(map[string]bool, len(keywords)),
		caseSensitive: caseSensitive,
	}
	for _, kw := range keywords {
		if caseSensitive {
			m.keywords[kw] = true
		} else {
			m.keywords[strings.ToLower(kw)] = true
		}
	}
	return m
}

// Match returns all keyword matches as spans.
func (m *KeywordTokenMatcher) Match(text string) []Span {
	var spans []Span
	
	// Simple tokenization by whitespace and punctuation
	words := tokenize(text)
	
	for _, word := range words {
		checkWord := word.text
		if !m.caseSensitive {
			checkWord = strings.ToLower(checkWord)
		}
		if m.keywords[checkWord] {
			spans = append(spans, Span{
				Start: word.startCP,
				End:   word.endCP,
				Text:  word.text,
			})
		}
	}
	return spans
}

// KeywordSubstringMatcher matches keywords as substrings.
type KeywordSubstringMatcher struct {
	keywords      []string
	caseSensitive bool
}

// NewKeywordSubstringMatcher creates a new substring-based keyword matcher.
func NewKeywordSubstringMatcher(keywords []string, caseSensitive bool) *KeywordSubstringMatcher {
	kws := make([]string, len(keywords))
	for i, kw := range keywords {
		if caseSensitive {
			kws[i] = kw
		} else {
			kws[i] = strings.ToLower(kw)
		}
	}
	return &KeywordSubstringMatcher{
		keywords:      kws,
		caseSensitive: caseSensitive,
	}
}

// Match returns all substring matches as spans.
func (m *KeywordSubstringMatcher) Match(text string) []Span {
	var spans []Span
	searchText := text
	if !m.caseSensitive {
		searchText = strings.ToLower(text)
	}

	for _, kw := range m.keywords {
		start := 0
		lastByteOffset := 0
		lastCPOffset := 0

		for {
			idx := strings.Index(searchText[start:], kw)
			if idx == -1 {
				break
			}
			byteStart := start + idx
			byteEnd := byteStart + len(kw)

			// Calculate gap between last match and current match start
			gapCP := utf8.RuneCountInString(text[lastByteOffset:byteStart])
			startCP := lastCPOffset + gapCP

			matchText := text[byteStart:byteEnd]
			matchCP := utf8.RuneCountInString(matchText)
			endCP := startCP + matchCP

			spans = append(spans, Span{
				Start: startCP,
				End:   endCP,
				Text:  matchText,
			})
			start = byteEnd
			lastByteOffset = byteEnd
			lastCPOffset = endCP
		}
	}
	return spans
}

type token struct {
	text    string
	startCP int
	endCP   int
}

func tokenize(text string) []token {
	var tokens []token
	var currentToken strings.Builder
	var tokenStartCP int
	cpIndex := 0

	for i, r := range text {
		_ = i // byte index not needed
		isWordChar := (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') ||
			(r >= '0' && r <= '9') || r == '_' || r == '-' || r >= 0x80

		if isWordChar {
			if currentToken.Len() == 0 {
				tokenStartCP = cpIndex
			}
			currentToken.WriteRune(r)
		} else {
			if currentToken.Len() > 0 {
				tokens = append(tokens, token{
					text:    currentToken.String(),
					startCP: tokenStartCP,
					endCP:   cpIndex,
				})
				currentToken.Reset()
			}
		}
		cpIndex++
	}

	if currentToken.Len() > 0 {
		tokens = append(tokens, token{
			text:    currentToken.String(),
			startCP: tokenStartCP,
			endCP:   cpIndex,
		})
	}

	return tokens
}
