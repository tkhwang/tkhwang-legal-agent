package retrieval

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHealth(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/health" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	}))
	defer server.Close()

	health, err := New(server.URL+"/", server.Client()).Health(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if health.Status != "ok" {
		t.Errorf("status = %q, want ok", health.Status)
	}
}

func TestHealthReportsServerError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer server.Close()

	if _, err := New(server.URL, server.Client()).Health(t.Context()); err == nil {
		t.Fatal("expected an error for status 503")
	}
}

func TestSearch(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/search" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		var body map[string]string
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body["query"] != "탄핵소추" {
			t.Errorf("body = %v, err = %v", body, err)
		}
		_, _ = w.Write([]byte(`{"hits":[{"id":"constitution:65","label":"제65조","source":"법제처","score":2.5,"units":[{"id":"constitution:65:1","text":"①대통령"}]}]}`))
	}))
	defer server.Close()

	hits, err := New(server.URL, server.Client()).Search(t.Context(), "탄핵소추")
	if err != nil {
		t.Fatal(err)
	}
	if len(hits) != 1 || hits[0].ID != "constitution:65" || hits[0].Source != "법제처" || hits[0].Units[0].Text != "①대통령" {
		t.Errorf("hits = %+v", hits)
	}
}

func TestSearchReportsBadResponses(t *testing.T) {
	tests := map[string]struct {
		status int
		body   string
	}{
		"server error": {http.StatusInternalServerError, `{"hits":[]}`},
		"not json":     {http.StatusOK, `<html>`},
		"missing hits": {http.StatusOK, `{}`},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(test.status)
				_, _ = w.Write([]byte(test.body))
			}))
			defer server.Close()

			if _, err := New(server.URL, server.Client()).Search(t.Context(), "탄핵"); err == nil {
				t.Fatal("expected an error")
			}
		})
	}
}
