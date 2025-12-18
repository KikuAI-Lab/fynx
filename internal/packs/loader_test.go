package packs

import (
	"crypto/ed25519"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/fynx-ai/fynx/pkg/schema"
)

func TestLoader_LoadAndVerify(t *testing.T) {
	pub, priv, _ := ed25519.GenerateKey(nil)

	pack := &schema.CompiledPack{
		Manifest: schema.Manifest{
			PackID:   "test",
			Version:  "1.0.0",
			PackHash: "deadbeef",
		},
	}

	hashBytes, _ := hex.DecodeString(pack.Manifest.PackHash)
	signature := ed25519.Sign(priv, hashBytes)

	tempDir := t.TempDir()
	packPath := filepath.Join(tempDir, "test.json")
	sigPath := filepath.Join(tempDir, "test.sig")

	data, _ := json.Marshal(pack)
	os.WriteFile(packPath, data, 0644)
	os.WriteFile(sigPath, signature, 0644)

	loader := NewLoader(pub)
	loaded, err := loader.Load(packPath)
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}

	if loaded.Manifest.PackID != "test" {
		t.Errorf("Expected pack_id test, got %s", loaded.Manifest.PackID)
	}

	// Test invalid signature
	os.WriteFile(sigPath, []byte("invalid"), 0644)
	_, err = loader.Load(packPath)
	if err == nil {
		t.Error("Expected error for invalid signature, got nil")
	}
}

func TestLoader_LoadDir(t *testing.T) {
	tempDir := t.TempDir()

	pack1 := schema.CompiledPack{Manifest: schema.Manifest{PackID: "p1"}}
	pack2 := schema.CompiledPack{Manifest: schema.Manifest{PackID: "p2"}}

	d1, _ := json.Marshal(pack1)
	d2, _ := json.Marshal(pack2)

	os.WriteFile(filepath.Join(tempDir, "p1.json"), d1, 0644)
	os.WriteFile(filepath.Join(tempDir, "p2.json"), d2, 0644)
	os.WriteFile(filepath.Join(tempDir, "not-a-pack.txt"), []byte("hi"), 0644)

	loader := NewLoader(nil)
	packs, err := loader.LoadDir(tempDir)
	if err != nil {
		t.Fatalf("LoadDir failed: %v", err)
	}

	if len(packs) != 2 {
		t.Errorf("Expected 2 packs, got %d", len(packs))
	}
}
