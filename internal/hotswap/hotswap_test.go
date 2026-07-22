package hotswap

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/fynx-ai/fynx/internal/engine"
	"github.com/fynx-ai/fynx/internal/packs"
	"github.com/fynx-ai/fynx/internal/registry"
	"github.com/fynx-ai/fynx/pkg/schema"
)

func TestManager_Refresh(t *testing.T) {
	err := os.MkdirAll("test_cache", 0755)
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll("test_cache")

	// Mock registry server
	packID := "test-pack"
	version := "1.1.0"

	pack := &schema.CompiledPack{
		Manifest: schema.Manifest{
			PackID:   packID,
			Name:     "Test Pack",
			Version:  version,
			PackHash: "deadbeef",
		},
	}
	packBytes, _ := json.Marshal(pack)

	index := registry.ChannelIndex{
		Channel:   "stable",
		UpdatedAt: time.Now(),
		Packs: []registry.PackEntry{
			{PackID: packID, Version: version},
		},
	}
	indexBytes, _ := json.Marshal(index)

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/channels/stable/index.json":
			if _, err := w.Write(indexBytes); err != nil {
				t.Errorf("write index response: %v", err)
			}
		case fmt.Sprintf("/packs/%s/%s/pack.json", packID, version):
			if _, err := w.Write(packBytes); err != nil {
				t.Errorf("write pack response: %v", err)
			}
		case fmt.Sprintf("/packs/%s/%s/pack.sig", packID, version):
			if _, err := w.Write([]byte("sig")); err != nil {
				t.Errorf("write signature response: %v", err)
			}
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer ts.Close()

	classifier := engine.NewClassifier("test")
	loader := packs.NewLoader(nil) // No verification for test
	regClient := registry.NewClient(ts.URL, "test_cache")

	manager := NewManager(Config{
		Classifier:     classifier,
		Loader:         loader,
		RegistryClient: regClient,
		Interval:       100 * time.Millisecond,
	})

	ctx := context.Background()

	// Test Refresh
	err = manager.Refresh(ctx)
	if err != nil {
		t.Fatalf("Refresh failed: %v", err)
	}

	// Verify pack is loaded
	p := classifier.GetPack(packID)
	if p == nil {
		t.Fatal("Pack was not loaded into classifier")
	}
	if p.Version != version {
		t.Errorf("Expected version %s, got %s", version, p.Version)
	}
}

func TestManager_StartStop(t *testing.T) {
	classifier := engine.NewClassifier("test")
	loader := packs.NewLoader(nil)

	manager := NewManager(Config{
		Classifier: classifier,
		Loader:     loader,
		Interval:   10 * time.Millisecond,
	})

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	manager.Start(ctx)

	manager.mu.Lock()
	running := manager.running
	manager.mu.Unlock()

	if !running {
		t.Error("Manager should be running")
	}

	manager.Stop()

	manager.mu.Lock()
	running = manager.running
	manager.mu.Unlock()

	if running {
		t.Error("Manager should not be running")
	}
}
