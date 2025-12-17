// Package crypto handles Ed25519 key management for pack signing.
package crypto

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"os"
)

// GenerateKeyPair generates a new Ed25519 key pair.
func GenerateKeyPair() (ed25519.PublicKey, ed25519.PrivateKey, error) {
	return ed25519.GenerateKey(rand.Reader)
}

// SavePrivateKey saves a private key to a file in hex format.
func SavePrivateKey(key ed25519.PrivateKey, path string) error {
	encoded := hex.EncodeToString(key)
	return os.WriteFile(path, []byte(encoded), 0600)
}

// SavePublicKey saves a public key to a file in hex format.
func SavePublicKey(key ed25519.PublicKey, path string) error {
	encoded := hex.EncodeToString(key)
	return os.WriteFile(path, []byte(encoded), 0644)
}

// LoadPrivateKey loads a private key from a hex-encoded file.
func LoadPrivateKey(path string) (ed25519.PrivateKey, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading private key: %w", err)
	}
	decoded, err := hex.DecodeString(string(data))
	if err != nil {
		return nil, fmt.Errorf("decoding private key: %w", err)
	}
	if len(decoded) != ed25519.PrivateKeySize {
		return nil, fmt.Errorf("invalid private key size: got %d, want %d", len(decoded), ed25519.PrivateKeySize)
	}
	return ed25519.PrivateKey(decoded), nil
}

// LoadPublicKey loads a public key from a hex-encoded file.
func LoadPublicKey(path string) (ed25519.PublicKey, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading public key: %w", err)
	}
	decoded, err := hex.DecodeString(string(data))
	if err != nil {
		return nil, fmt.Errorf("decoding public key: %w", err)
	}
	if len(decoded) != ed25519.PublicKeySize {
		return nil, fmt.Errorf("invalid public key size: got %d, want %d", len(decoded), ed25519.PublicKeySize)
	}
	return ed25519.PublicKey(decoded), nil
}

// Verify verifies a signature against a hash using the public key.
func Verify(publicKey ed25519.PublicKey, hash []byte, signature []byte) bool {
	return ed25519.Verify(publicKey, hash, signature)
}
