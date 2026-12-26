package llm

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/openai/openai-go/v3/option"
)

const testKey = "sk-test-secret"

var sources = []Source{{ID: "constitution:65", Title: "대한민국헌법 제65조", Text: "②탄핵소추 정족수"}}

func message(status, content string) string {
	return fmt.Sprintf(`{"id":"r","object":"response","status":%q,"output":[{"type":"message","role":"assistant","content":[%s]}]}`, status, content)
}

func outputText(text string) string {
	return fmt.Sprintf(`{"type":"output_text","annotations":[],"text":%q}`, text)
}

func newTestClient(t *testing.T, handler http.HandlerFunc) *OpenAI {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	return NewOpenAI(testKey, "test-model", option.WithBaseURL(server.URL), option.WithMaxRetries(0))
}

func respond(status int, body string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = io.WriteString(w, body)
	}
}

func TestAnswerSendsSourcesAndReturnsDraft(t *testing.T) {
	var request struct {
		Model string `json:"model"`
		Input string `json:"input"`
		Store *bool  `json:"store"`
		Text  struct {
			Format struct {
				Type   string `json:"type"`
				Strict bool   `json:"strict"`
			} `json:"format"`
		} `json:"text"`
	}
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/responses" || r.Header.Get("Authorization") != "Bearer "+testKey {
			t.Errorf("unexpected request: %s", r.URL.Path)
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Error(err)
		}
		respond(http.StatusOK, message("completed", outputText(`{"answerable":true,"sentences":[{"text":"3분의 2입니다.","citations":["constitution:65"]}]}`)))(w, r)
	})

	draft, err := client.Answer(t.Context(), "몇 명이 찬성해야 하나?", sources)
	if err != nil {
		t.Fatal(err)
	}
	want := Draft{Answerable: true, Sentences: []Sentence{{Text: "3분의 2입니다.", Citations: []string{"constitution:65"}}}}
	if !reflect.DeepEqual(draft, want) {
		t.Errorf("draft = %+v, want %+v", draft, want)
	}
	for _, part := range []string{"몇 명이 찬성해야 하나?", "constitution:65", "대한민국헌법 제65조", "②탄핵소추 정족수"} {
		if !strings.Contains(request.Input, part) {
			t.Errorf("input does not contain %q", part)
		}
	}
	if request.Model != "test-model" || request.Store == nil || *request.Store {
		t.Errorf("model = %q, store = %v", request.Model, request.Store)
	}
	if request.Text.Format.Type != "json_schema" || !request.Text.Format.Strict {
		t.Errorf("format = %+v", request.Text.Format)
	}
}

func TestSearchTermsReturnsTheModelsTerms(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil || !strings.Contains(string(body), "2번 할 수 있어?") {
			t.Errorf("question is missing: %s, err = %v", body, err)
		}
		respond(http.StatusOK, message("completed", outputText(`{"terms":["중임","임기"]}`)))(w, r)
	})

	terms, err := client.SearchTerms(t.Context(), "2번 할 수 있어?")
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"중임", "임기"}; !reflect.DeepEqual(terms, want) {
		t.Errorf("terms = %q, want %q", terms, want)
	}
}

func TestAnswerWithoutKeyDoesNotCallTheAPI(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { t.Error("API was called") }))
	defer server.Close()

	_, err := NewOpenAI("", "test-model", option.WithBaseURL(server.URL)).Answer(t.Context(), "질문", sources)
	if !errors.Is(err, ErrNotConfigured) {
		t.Fatalf("err = %v, want ErrNotConfigured", err)
	}
}

func TestAnswerReportsUnusableResponses(t *testing.T) {
	tests := map[string]struct {
		body string
		want error
	}{
		"refusal":            {message("completed", `{"type":"refusal","refusal":"no"}`), ErrRefused},
		"cut off":            {message("incomplete", outputText(`{"answerable":true,"sent`)), ErrInvalidResponse},
		"not json":           {message("completed", outputText("3분의 2입니다.")), ErrInvalidResponse},
		"missing answerable": {message("completed", outputText(`{"sentences":[]}`)), ErrInvalidResponse},
		"empty output":       {`{"id":"r","object":"response","status":"completed","output":[]}`, ErrInvalidResponse},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			_, err := newTestClient(t, respond(http.StatusOK, test.body)).Answer(t.Context(), "질문", sources)
			if !errors.Is(err, test.want) {
				t.Fatalf("err = %v, want %v", err, test.want)
			}
		})
	}
}

func TestAnswerErrorDoesNotContainTheKey(t *testing.T) {
	client := newTestClient(t, respond(http.StatusUnauthorized, `{"error":{"message":"Incorrect API key provided: `+testKey+`"}}`))

	_, err := client.Answer(t.Context(), "질문", sources)
	if err == nil || strings.Contains(err.Error(), testKey) {
		t.Fatalf("err = %v, want an error without the key", err)
	}
}

func TestAnswerStopsAtTheDeadline(t *testing.T) {
	release := make(chan struct{})
	client := newTestClient(t, func(http.ResponseWriter, *http.Request) { <-release })
	t.Cleanup(func() { close(release) })
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Millisecond)
	defer cancel()

	if _, err := client.Answer(ctx, "질문", sources); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("err = %v, want a deadline error", err)
	}
}
