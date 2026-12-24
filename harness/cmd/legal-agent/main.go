// Command legal-agent runs the agent harness. For now it only checks that retrieval is reachable.
package main

import (
	"cmp"
	"context"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/tkhwang/tkhwang-legal-agent/harness/internal/retrieval"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "legal-agent:", err)
		os.Exit(1)
	}
}

func run() error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	url := cmp.Or(os.Getenv("RETRIEVAL_URL"), "http://127.0.0.1:8000")
	health, err := retrieval.New(url, http.DefaultClient).Health(ctx)
	if err != nil {
		return err
	}
	fmt.Printf("retrieval (%s): %s\n", url, health.Status)
	return nil
}
