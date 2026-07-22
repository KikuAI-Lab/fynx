package registry

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"
)

func TestClient_FetchChannelIndex(t *testing.T) {
	expected := &ChannelIndex{
		Channel:   "stable",
		UpdatedAt: time.Now().Truncate(time.Second),
		Packs: []PackEntry{
			{PackID: "spam", Version: "1.0.0"},
		},
	}

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/channels/stable/index.json" {
			t.Errorf("Unexpected path: %s", r.URL.Path)
		}
		if err := json.NewEncoder(w).Encode(expected); err != nil {
			t.Errorf("encode channel index: %v", err)
		}
	}))
	defer ts.Close()

	client := NewClient(ts.URL, "test_cache")
	index, err := client.FetchChannelIndex(context.Background(), "stable")
	if err != nil {
		t.Fatalf("FetchChannelIndex failed: %v", err)
	}

	if index.Channel != expected.Channel {
		t.Errorf("Expected channel %s, got %s", expected.Channel, index.Channel)
	}
	if len(index.Packs) != len(expected.Packs) {
		t.Errorf("Expected %d packs, got %d", len(expected.Packs), len(index.Packs))
	}
}

func TestClient_FetchPack(t *testing.T) {
	cacheDir := "test_cache_pack"
	defer os.RemoveAll(cacheDir)

	packData := []byte(`{"manifest": {"pack_id": "test"}}`)
	sigData := []byte("signature-bytes")

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/packs/test/1.0.0/pack.json":
			if _, err := w.Write(packData); err != nil {
				t.Errorf("write pack data: %v", err)
			}
		case "/packs/test/1.0.0/pack.sig":
			if _, err := w.Write(sigData); err != nil {
				t.Errorf("write signature data: %v", err)
			}
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer ts.Close()

	client := NewClient(ts.URL, cacheDir)
	path, err := client.FetchPack(context.Background(), "test", "1.0.0")
	if err != nil {
		t.Fatalf("FetchPack failed: %v", err)
	}

	// Verify file exists
	if _, err := os.Stat(path); os.IsNotExist(err) {
		t.Errorf("Pack file was not created at %s", path)
	}

	// Verify content
	data, _ := os.ReadFile(path)
	if string(data) != string(packData) {
		t.Error("Pack data mismatch")
	}

	// Verify signature
	sigPath := path[:len(path)-5] + ".sig" // remove .json, add .sig
	if _, err := os.Stat(sigPath); os.IsNotExist(err) {
		t.Errorf("Signature file was not created at %s", sigPath)
	}
}
