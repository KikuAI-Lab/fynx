package compiler

import (
	"crypto/ed25519"
	"testing"

	"github.com/fynx-ai/fynx/pkg/crypto"
)

func TestCompiler_BasicCompile(t *testing.T) {
	yaml := `
id: test-pack
name: Test Pack
version: "1.0.0"
rules:
  - id: test-001
    path: spam.test
    severity: high
    rationale: Test rule
    type: keyword_token
    keywords:
      - spam
      - test
`

	c := New(nil)
	pack, err := c.Compile([]byte(yaml))
	if err != nil {
		t.Fatalf("Compile failed: %v", err)
	}

	if pack.Manifest.PackID != "test-pack" {
		t.Errorf("Expected pack ID 'test-pack', got '%s'", pack.Manifest.PackID)
	}
	if pack.Manifest.Version != "1.0.0" {
		t.Errorf("Expected version '1.0.0', got '%s'", pack.Manifest.Version)
	}
	if len(pack.Rules) != 1 {
		t.Errorf("Expected 1 rule, got %d", len(pack.Rules))
	}
	if pack.Manifest.PackHash == "" {
		t.Error("Expected pack hash to be set")
	}
}

func TestCompiler_ValidationErrors(t *testing.T) {
	tests := []struct {
		name    string
		yaml    string
		wantErr string
	}{
		{
			name: "missing pack id",
			yaml: `
version: "1.0.0"
rules:
  - id: test-001
    path: spam
    severity: high
    rationale: Test
    type: keyword_token
    keywords: [test]
`,
			wantErr: "pack id is required",
		},
		{
			name: "missing version",
			yaml: `
id: test
rules:
  - id: test-001
    path: spam
    severity: high
    rationale: Test
    type: keyword_token
    keywords: [test]
`,
			wantErr: "pack version is required",
		},
		{
			name: "invalid severity",
			yaml: `
id: test
version: "1.0.0"
rules:
  - id: test-001
    path: spam
    severity: extreme
    rationale: Test
    type: keyword_token
    keywords: [test]
`,
			wantErr: "invalid severity",
		},
		{
			name: "invalid rule type",
			yaml: `
id: test
version: "1.0.0"
rules:
  - id: test-001
    path: spam
    severity: high
    rationale: Test
    type: invalid_type
    keywords: [test]
`,
			wantErr: "invalid type",
		},
		{
			name: "missing pattern for regex",
			yaml: `
id: test
version: "1.0.0"
rules:
  - id: test-001
    path: spam
    severity: high
    rationale: Test
    type: regex
`,
			wantErr: "pattern is required",
		},
		{
			name: "invalid regex",
			yaml: `
id: test
version: "1.0.0"
rules:
  - id: test-001
    path: spam
    severity: high
    rationale: Test
    type: regex
    pattern: "[invalid"
`,
			wantErr: "invalid regex",
		},
		{
			name: "duplicate rule id",
			yaml: `
id: test
version: "1.0.0"
rules:
  - id: test-001
    path: spam
    severity: high
    rationale: Test
    type: keyword_token
    keywords: [test]
  - id: test-001
    path: spam2
    severity: low
    rationale: Test2
    type: keyword_token
    keywords: [test2]
`,
			wantErr: "duplicate id",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := New(nil)
			_, err := c.Compile([]byte(tt.yaml))
			if err == nil {
				t.Fatal("Expected error, got nil")
			}
			if tt.wantErr != "" && !contains(err.Error(), tt.wantErr) {
				t.Errorf("Expected error containing '%s', got '%s'", tt.wantErr, err.Error())
			}
		})
	}
}

func TestCompiler_DeterministicHash(t *testing.T) {
	yaml := `
id: test-pack
version: "1.0.0"
rules:
  - id: z-rule
    path: spam
    severity: high
    rationale: Z rule
    type: keyword_token
    keywords: [z, y, x]
  - id: a-rule
    path: spam
    severity: low
    rationale: A rule
    type: keyword_token
    keywords: [a, b, c]
`

	c := New(nil)

	// Compile multiple times and verify hash is the same
	var firstHash string
	for i := 0; i < 5; i++ {
		pack, err := c.Compile([]byte(yaml))
		if err != nil {
			t.Fatalf("Compile failed: %v", err)
		}
		if i == 0 {
			firstHash = pack.Manifest.PackHash
		} else if pack.Manifest.PackHash != firstHash {
			t.Errorf("Non-deterministic hash: expected %s, got %s", firstHash, pack.Manifest.PackHash)
		}
	}
}

func TestCompiler_Signing(t *testing.T) {
	pub, priv, err := crypto.GenerateKeyPair()
	if err != nil {
		t.Fatalf("GenerateKeyPair failed: %v", err)
	}

	yaml := `
id: test-pack
version: "1.0.0"
rules:
  - id: test-001
    path: spam
    severity: high
    rationale: Test
    type: keyword_token
    keywords: [spam]
`

	c := New(priv)
	pack, err := c.Compile([]byte(yaml))
	if err != nil {
		t.Fatalf("Compile failed: %v", err)
	}

	sig, err := c.Sign(pack)
	if err != nil {
		t.Fatalf("Sign failed: %v", err)
	}

	// Verify signature
	hashBytes := []byte(pack.Manifest.PackHash)
	// Decode hex to bytes
	decoded := make([]byte, len(hashBytes)/2)
	for i := 0; i < len(decoded); i++ {
		decoded[i] = hexToByte(hashBytes[i*2])<<4 | hexToByte(hashBytes[i*2+1])
	}

	if !ed25519.Verify(pub, decoded, sig) {
		t.Error("Signature verification failed")
	}
}

func TestCompiler_DisabledRules(t *testing.T) {
	yaml := `
id: test-pack
version: "1.0.0"
rules:
  - id: enabled-rule
    path: spam
    severity: high
    rationale: Enabled
    type: keyword_token
    keywords: [spam]
  - id: disabled-rule
    path: spam
    severity: low
    rationale: Disabled
    type: keyword_token
    keywords: [test]
    enabled: false
`

	c := New(nil)
	pack, err := c.Compile([]byte(yaml))
	if err != nil {
		t.Fatalf("Compile failed: %v", err)
	}

	if len(pack.Rules) != 1 {
		t.Errorf("Expected 1 rule (disabled excluded), got %d", len(pack.Rules))
	}
	if pack.Rules[0].ID != "enabled-rule" {
		t.Errorf("Expected 'enabled-rule', got '%s'", pack.Rules[0].ID)
	}
}

func TestCompiler_TaxonomyExtraction(t *testing.T) {
	yaml := `
id: test-pack
version: "1.0.0"
rules:
  - id: rule-1
    path: spam.promotional.aggressive
    severity: high
    rationale: Test
    type: keyword_token
    keywords: [test]
  - id: rule-2
    path: abuse.harassment
    severity: high
    rationale: Test
    type: keyword_token
    keywords: [test2]
`

	c := New(nil)
	pack, err := c.Compile([]byte(yaml))
	if err != nil {
		t.Fatalf("Compile failed: %v", err)
	}

	// Should extract full taxonomy tree
	expected := []string{
		"abuse",
		"abuse.harassment",
		"spam",
		"spam.promotional",
		"spam.promotional.aggressive",
	}

	if len(pack.Taxonomy) != len(expected) {
		t.Errorf("Expected %d taxonomy entries, got %d", len(expected), len(pack.Taxonomy))
	}

	for i, e := range expected {
		if pack.Taxonomy[i] != e {
			t.Errorf("Taxonomy[%d]: expected '%s', got '%s'", i, e, pack.Taxonomy[i])
		}
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && containsHelper(s, substr))
}

func containsHelper(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

func hexToByte(c byte) byte {
	switch {
	case c >= '0' && c <= '9':
		return c - '0'
	case c >= 'a' && c <= 'f':
		return c - 'a' + 10
	case c >= 'A' && c <= 'F':
		return c - 'A' + 10
	}
	return 0
}
