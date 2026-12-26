// Package retrieval calls the search API defined in contracts/retrieval.openapi.yaml.
package retrieval

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

type Client struct {
	baseURL string
	http    *http.Client
}

type Health struct {
	Status string `json:"status"`
}

// Unit is a paragraph (항) or item (호) of a provision.
type Unit struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	Text  string `json:"text"`
	Units []Unit `json:"units"`
}

// Hit is a provision (조) that matched a query.
type Hit struct {
	ID            string  `json:"id"`
	Label         string  `json:"label"`
	Heading       string  `json:"heading"`
	EffectiveDate string  `json:"effective_date"`
	Text          string  `json:"text"`
	Units         []Unit  `json:"units"`
	LawTitle      string  `json:"law_title"`
	Source        string  `json:"source"`
	Score         float64 `json:"score"`
}

func New(baseURL string, httpClient *http.Client) *Client {
	return &Client{baseURL: strings.TrimRight(baseURL, "/"), http: httpClient}
}

func (c *Client) Health(ctx context.Context) (Health, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/health", nil)
	if err != nil {
		return Health{}, fmt.Errorf("build health request: %w", err)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return Health{}, fmt.Errorf("call retrieval: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return Health{}, fmt.Errorf("retrieval health: unexpected status %s", resp.Status)
	}
	var health Health
	if err := json.NewDecoder(resp.Body).Decode(&health); err != nil {
		return Health{}, fmt.Errorf("decode health response: %w", err)
	}
	return health, nil
}

// Search returns the provisions that match query, best first. No match is an empty result.
func (c *Client) Search(ctx context.Context, query string) ([]Hit, error) {
	body, err := json.Marshal(map[string]string{"query": query})
	if err != nil {
		return nil, fmt.Errorf("encode search request: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/search", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("build search request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("call retrieval: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("retrieval search: unexpected status %s", resp.Status)
	}
	var result struct {
		Hits *[]Hit `json:"hits"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decode search response: %w", err)
	}
	if result.Hits == nil {
		return nil, fmt.Errorf("decode search response: missing hits")
	}
	return *result.Hits, nil
}
