// Package registry handles fetching policy packs from remote registries.
package registry

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

// Client fetches packs from a registry.
type Client struct {
	baseURL    string
	httpClient *http.Client
	cacheDir   string
}

// ChannelIndex contains the list of packs in a channel.
type ChannelIndex struct {
	Channel   string      `json:"channel"`
	UpdatedAt time.Time   `json:"updated_at"`
	Packs     []PackEntry `json:"packs"`
}

// PackEntry is a pack reference in the channel index.
type PackEntry struct {
	PackID  string `json:"pack_id"`
	Version string `json:"version"`
	URL     string `json:"url,omitempty"`
}

// NewClient creates a new registry client.
func NewClient(baseURL string, cacheDir string) *Client {
	return &Client{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
		cacheDir: cacheDir,
	}
}

// FetchChannelIndex fetches the index for a channel.
func (c *Client) FetchChannelIndex(ctx context.Context, channel string) (*ChannelIndex, error) {
	url := fmt.Sprintf("%s/channels/%s/index.json", c.baseURL, channel)

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetching index: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status: %d", resp.StatusCode)
	}

	var index ChannelIndex
	if err := json.NewDecoder(resp.Body).Decode(&index); err != nil {
		return nil, fmt.Errorf("parsing index: %w", err)
	}

	return &index, nil
}

// FetchPack downloads a pack to the cache directory.
func (c *Client) FetchPack(ctx context.Context, packID, version string) (string, error) {
	// Check cache first
	cachePath := filepath.Join(c.cacheDir, fmt.Sprintf("%s-%s.json", packID, version))
	if _, err := os.Stat(cachePath); err == nil {
		return cachePath, nil
	}

	// Download pack
	url := fmt.Sprintf("%s/packs/%s/%s/pack.json", c.baseURL, packID, version)

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return "", fmt.Errorf("creating request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("fetching pack: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("unexpected status: %d", resp.StatusCode)
	}

	// Ensure cache directory exists
	if err := os.MkdirAll(c.cacheDir, 0755); err != nil {
		return "", fmt.Errorf("creating cache dir: %w", err)
	}

	// Write to cache
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("reading pack: %w", err)
	}

	if err := os.WriteFile(cachePath, data, 0644); err != nil {
		return "", fmt.Errorf("writing cache: %w", err)
	}

	// Also fetch signature
	sigURL := fmt.Sprintf("%s/packs/%s/%s/pack.sig", c.baseURL, packID, version)
	sigReq, _ := http.NewRequestWithContext(ctx, "GET", sigURL, nil)
	sigResp, err := c.httpClient.Do(sigReq)
	if err == nil && sigResp.StatusCode == http.StatusOK {
		sigData, readErr := io.ReadAll(sigResp.Body)
		sigResp.Body.Close()
		sigPath := filepath.Join(c.cacheDir, fmt.Sprintf("%s-%s.sig", packID, version))
		if readErr != nil {
			slog.Warn("failed to read pack signature", "pack", packID, "version", version, "error", readErr)
		} else if writeErr := os.WriteFile(sigPath, sigData, 0644); writeErr != nil {
			slog.Warn("failed to cache pack signature", "pack", packID, "version", version, "path", sigPath, "error", writeErr)
		}
	}

	return cachePath, nil
}

// FetchPacksFromChannel fetches all packs from a channel.
func (c *Client) FetchPacksFromChannel(ctx context.Context, channel string) ([]string, error) {
	index, err := c.FetchChannelIndex(ctx, channel)
	if err != nil {
		return nil, err
	}

	var paths []string
	for _, entry := range index.Packs {
		path, err := c.FetchPack(ctx, entry.PackID, entry.Version)
		if err != nil {
			return nil, fmt.Errorf("fetching %s@%s: %w", entry.PackID, entry.Version, err)
		}
		paths = append(paths, path)
	}

	return paths, nil
}
