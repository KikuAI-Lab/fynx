// Package packs handles loading, verification, and management of policy packs.
package packs

import (
	"crypto/ed25519"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/fynx-ai/fynx/pkg/schema"
)

var (
	ErrInvalidSignature = errors.New("invalid pack signature")
	ErrInvalidManifest  = errors.New("invalid pack manifest")
	ErrPackNotFound     = errors.New("pack not found")
)

// Loader handles loading and verifying policy packs.
type Loader struct {
	publicKey ed25519.PublicKey
}

// NewLoader creates a new pack loader with the given public key.
func NewLoader(publicKey ed25519.PublicKey) *Loader {
	return &Loader{publicKey: publicKey}
}

// Load loads and verifies a pack from a .fynxpack.json file.
func (l *Loader) Load(packPath string) (*schema.CompiledPack, error) {
	// Read pack JSON
	jsonPath := packPath
	if filepath.Ext(packPath) != ".json" {
		jsonPath = packPath + ".json"
	}

	packData, err := os.ReadFile(jsonPath)
	if err != nil {
		return nil, fmt.Errorf("reading pack: %w", err)
	}

	var pack schema.CompiledPack
	if err := json.Unmarshal(packData, &pack); err != nil {
		return nil, fmt.Errorf("parsing pack: %w", err)
	}

	// Verify signature if public key is configured
	if l.publicKey != nil {
		sigPath := packPath
		if filepath.Ext(sigPath) == ".json" {
			sigPath = sigPath[:len(sigPath)-5]
		}
		sigPath = sigPath + ".sig"

		signature, err := os.ReadFile(sigPath)
		if err != nil {
			return nil, fmt.Errorf("reading signature: %w", err)
		}

		if err := l.Verify(&pack, signature); err != nil {
			return nil, err
		}
	}

	return &pack, nil
}

// Verify verifies the signature of a pack.
func (l *Loader) Verify(pack *schema.CompiledPack, signature []byte) error {
	if l.publicKey == nil {
		return nil
	}

	hashBytes, err := hex.DecodeString(pack.Manifest.PackHash)
	if err != nil {
		return fmt.Errorf("decoding pack hash: %w", err)
	}

	if !ed25519.Verify(l.publicKey, hashBytes, signature) {
		return ErrInvalidSignature
	}

	return nil
}

// LoadDir loads all packs from a directory.
func (l *Loader) LoadDir(dir string) ([]*schema.CompiledPack, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("reading directory: %w", err)
	}

	var packs []*schema.CompiledPack
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		if filepath.Ext(entry.Name()) != ".json" {
			continue
		}

		pack, err := l.Load(filepath.Join(dir, entry.Name()))
		if err != nil {
			return nil, fmt.Errorf("loading %s: %w", entry.Name(), err)
		}
		packs = append(packs, pack)
	}

	return packs, nil
}
