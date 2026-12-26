// Command legal-agent serves the agent harness API used by the web app.
package main

import (
	"cmp"
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/tkhwang/tkhwang-legal-agent/harness/internal/ask"
	"github.com/tkhwang/tkhwang-legal-agent/harness/internal/llm"
	"github.com/tkhwang/tkhwang-legal-agent/harness/internal/retrieval"
	"github.com/tkhwang/tkhwang-legal-agent/harness/internal/server"
)

const (
	defaultModel    = "gpt-6-luna"
	askTimeout      = 60 * time.Second
	shutdownTimeout = 5 * time.Second
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "legal-agent:", err)
		os.Exit(1)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	log := slog.New(slog.NewTextHandler(os.Stderr, nil))
	retrievalURL := cmp.Or(os.Getenv("RETRIEVAL_URL"), "http://127.0.0.1:8000")
	apiKey := os.Getenv("OPENAI_API_KEY")
	if apiKey == "" {
		log.Warn("OPENAI_API_KEY is not set, so questions cannot be answered")
	}
	if os.Getenv("OPENAI_BASE_URL") != "" {
		log.Warn("OPENAI_BASE_URL is set, so the API key and questions go to that address instead of OpenAI")
	}
	model := cmp.Or(os.Getenv("OPENAI_MODEL"), defaultModel)
	asker := ask.New(retrieval.New(retrievalURL, http.DefaultClient), llm.NewOpenAI(apiKey, model))
	httpServer := &http.Server{
		Addr:              cmp.Or(os.Getenv("HARNESS_ADDR"), "127.0.0.1:8080"),
		Handler:           server.New(asker, askTimeout, log),
		ReadHeaderTimeout: 5 * time.Second,
		// Covers the request body only. Writing an answer may take up to askTimeout.
		ReadTimeout: 10 * time.Second,
	}

	failed := make(chan error, 1)
	go func() { failed <- httpServer.ListenAndServe() }()
	log.Info("listening", "addr", httpServer.Addr, "retrieval", retrievalURL, "model", model)

	select {
	case err := <-failed:
		return err
	case <-ctx.Done():
	}
	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("shut down: %w", err)
	}
	return nil
}
