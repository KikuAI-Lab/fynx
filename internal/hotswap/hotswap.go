// Package hotswap provides hot-reload functionality for policy packs.
package hotswap

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/fynx-ai/fynx/internal/engine"
	"github.com/fynx-ai/fynx/internal/packs"
	"github.com/fynx-ai/fynx/internal/registry"
	"github.com/fynx-ai/fynx/pkg/schema"
)

// Manager handles automatic pack updates and hot-swapping.
type Manager struct {
	classifier     *engine.Classifier
	loader         *packs.Loader
	registryClient *registry.Client
	channel        string
	interval       time.Duration

	mu           sync.Mutex
	lastVersions map[string]string
	stopCh       chan struct{}
	running      bool
}

// Config configures the hot-swap manager.
type Config struct {
	Classifier     *engine.Classifier
	Loader         *packs.Loader
	RegistryClient *registry.Client
	Channel        string
	Interval       time.Duration
}

// NewManager creates a new hot-swap manager.
func NewManager(cfg Config) *Manager {
	if cfg.Interval == 0 {
		cfg.Interval = 5 * time.Minute
	}
	if cfg.Channel == "" {
		cfg.Channel = "stable"
	}

	return &Manager{
		classifier:     cfg.Classifier,
		loader:         cfg.Loader,
		registryClient: cfg.RegistryClient,
		channel:        cfg.Channel,
		interval:       cfg.Interval,
		lastVersions:   make(map[string]string),
		stopCh:         make(chan struct{}),
	}
}

// Start begins automatic pack updates.
func (m *Manager) Start(ctx context.Context) {
	m.mu.Lock()
	if m.running {
		m.mu.Unlock()
		return
	}
	m.running = true
	m.mu.Unlock()

	// Initial load
	if err := m.refresh(ctx); err != nil && ctx.Err() == nil {
		slog.Error("initial pack refresh failed", "error", err)
	}

	go func() {
		ticker := time.NewTicker(m.interval)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-m.stopCh:
				return
			case <-ticker.C:
				if err := m.refresh(ctx); err != nil && ctx.Err() == nil {
					slog.Error("periodic pack refresh failed", "error", err)
				}
			}
		}
	}()
}

// Stop stops automatic pack updates.
func (m *Manager) Stop() {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.running {
		close(m.stopCh)
		m.running = false
	}
}

// Refresh manually triggers a pack refresh.
func (m *Manager) Refresh(ctx context.Context) error {
	return m.refresh(ctx)
}

func (m *Manager) refresh(ctx context.Context) error {
	if m.registryClient == nil {
		return nil
	}

	slog.Info("checking for pack updates", "channel", m.channel)

	index, err := m.registryClient.FetchChannelIndex(ctx, m.channel)
	if err != nil {
		slog.Error("failed to fetch channel index", "error", err)
		return err
	}

	// Check for updates
	needsUpdate := false
	for _, entry := range index.Packs {
		m.mu.Lock()
		lastVersion := m.lastVersions[entry.PackID]
		m.mu.Unlock()

		if lastVersion != entry.Version {
			needsUpdate = true
			break
		}
	}

	if !needsUpdate {
		slog.Debug("no pack updates available")
		return nil
	}

	// Fetch and load updated packs
	slog.Info("updating packs", "count", len(index.Packs))

	newPacks := make([]*schema.CompiledPack, 0, len(index.Packs))
	for _, entry := range index.Packs {
		path, err := m.registryClient.FetchPack(ctx, entry.PackID, entry.Version)
		if err != nil {
			slog.Error("failed to fetch pack", "pack", entry.PackID, "error", err)
			return err
		}

		pack, err := m.loader.Load(path)
		if err != nil {
			slog.Error("failed to load pack", "pack", entry.PackID, "error", err)
			return err
		}

		newPacks = append(newPacks, pack)
	}

	// Atomic swap - load all packs into classifier
	for _, pack := range newPacks {
		if err := m.classifier.LoadPack(pack); err != nil {
			slog.Error("failed to load pack into classifier", "pack", pack.Manifest.PackID, "error", err)
			return err
		}
		slog.Info("loaded pack", "pack", pack.Manifest.PackID, "version", pack.Manifest.Version)
	}

	// Update version tracking
	m.mu.Lock()
	for _, entry := range index.Packs {
		m.lastVersions[entry.PackID] = entry.Version
	}
	m.mu.Unlock()

	slog.Info("pack update complete", "packs", len(newPacks))
	return nil
}
