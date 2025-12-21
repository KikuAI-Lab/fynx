package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/fynx-ai/fynx/internal/api"
	"github.com/fynx-ai/fynx/internal/engine"
	"github.com/fynx-ai/fynx/internal/packs"
	"github.com/fynx-ai/fynx/pkg/crypto"
)

var version = "0.1.0"

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// Initialize classifier
	classifier := engine.NewClassifier(version)

	// Load packs from directory if configured
	packsDir := os.Getenv("FYNX_PACKS_DIR")
	if packsDir == "" {
		packsDir = "./packs"
	}

	// Load public key for verification if configured
	var pubKey []byte
	pubKeyPath := os.Getenv("FYNX_PUBLIC_KEY")
	if pubKeyPath != "" {
		var err error
		pubKey, err = crypto.LoadPublicKey(pubKeyPath)
		if err != nil {
			slog.Warn("failed to load public key, signature verification disabled", "error", err)
		}
	}

	// Load packs
	loader := packs.NewLoader(pubKey)
	if _, err := os.Stat(packsDir); err == nil {
		loadedPacks, err := loader.LoadDir(packsDir)
		if err != nil {
			slog.Error("failed to load packs", "error", err, "dir", packsDir)
		} else {
			for _, pack := range loadedPacks {
				if err := classifier.LoadPack(pack); err != nil {
					slog.Error("failed to load pack", "error", err, "pack", pack.Manifest.PackID)
				} else {
					slog.Info("loaded pack", "pack", pack.Manifest.PackID, "version", pack.Manifest.Version, "rules", pack.Manifest.RuleCount)
				}
			}
		}
	}

	// Create API handler
	handler := api.NewHandler(classifier, api.Config{
		MaxTextLength:   100000,
		MaxBatchSize:    100,
		DefaultRateLimit: 1000,
		EnableDashboard: true,
		Version:         version,
	})

	// Parse auth tokens
	if tokenList := os.Getenv("FYNX_AUTH_TOKENS"); tokenList != "" {
		for _, t := range strings.Split(tokenList, ",") {
			t = strings.TrimSpace(t)
			if t != "" {
				handler.AddAPIKey(t)
			}
		}
	}

	// Register routes
	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)

	slog.Info("starting fynx-server",
		"port", port,
		"version", version,
		"packs", len(classifier.PackVersions()),
		"dashboard", "http://localhost:"+port+"/dashboard",
	)

	server := &http.Server{
		Addr:         ":" + port,
		Handler:      mux,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Graceful shutdown handling
	shutdownChan := make(chan os.Signal, 1)
	signal.Notify(shutdownChan, os.Interrupt, syscall.SIGTERM)

	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("server error", "error", err)
			os.Exit(1)
		}
	}()

	// Wait for shutdown signal
	<-shutdownChan
	slog.Info("shutting down server...")

	// Give outstanding requests 30 seconds to complete
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		slog.Error("server shutdown error", "error", err)
		os.Exit(1)
	}

	slog.Info("server stopped gracefully")
}
