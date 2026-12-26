package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/tkhwang/tkhwang-legal-agent/harness/internal/ask"
	"github.com/tkhwang/tkhwang-legal-agent/harness/internal/llm"
	"github.com/tkhwang/tkhwang-legal-agent/harness/internal/retrieval"
)

type askFunc func(ctx context.Context, question string) (ask.Answer, error)

func (f askFunc) Ask(ctx context.Context, question string) (ask.Answer, error) {
	return f(ctx, question)
}

func fail(err error) askFunc {
	return func(context.Context, string) (ask.Answer, error) { return ask.Answer{}, err }
}

func post(t *testing.T, asker askFunc, body string) *httptest.ResponseRecorder {
	t.Helper()
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/api/ask", strings.NewReader(body))
	New(asker, 20*time.Millisecond, slog.New(slog.DiscardHandler)).ServeHTTP(recorder, request)
	return recorder
}

func TestAskReturnsAnswerWithCitedProvisions(t *testing.T) {
	var got string
	recorder := post(t, func(_ context.Context, question string) (ask.Answer, error) {
		got = question
		return ask.Answer{
			Sentences: []llm.Sentence{{Text: "답변입니다.", Citations: []string{"constitution:65"}}},
			Provisions: []retrieval.Hit{{
				ID: "constitution:65", Label: "제65조", Source: "법제처",
				Units: []retrieval.Unit{{ID: "constitution:65:1", Text: "①대통령"}},
			}},
		}, nil
	}, `{"question":"  탄핵소추  "}`)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, body %s", recorder.Code, recorder.Body)
	}
	if got != "탄핵소추" {
		t.Errorf("question = %q, want it trimmed", got)
	}
	var response askResponse
	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	if response.Status != "answered" || len(response.Sentences) != 1 || len(response.Provisions) != 1 {
		t.Fatalf("response = %+v", response)
	}
	if s := response.Sentences[0]; s.Text != "답변입니다." || len(s.Citations) != 1 || s.Citations[0] != "constitution:65" {
		t.Errorf("sentence = %+v", s)
	}
	if p := response.Provisions[0]; p.ID != "constitution:65" || p.Source != "법제처" || len(p.Units) != 1 || p.Units[0].Text != "①대통령" {
		t.Errorf("provision lost its text or source: %+v", p)
	}
}

func TestAskWithoutEvidenceIsNotAnError(t *testing.T) {
	recorder := post(t, fail(nil), `{"question":"xyz"}`)

	want := `{"status":"no_evidence","sentences":[],"provisions":[]}`
	if recorder.Code != http.StatusOK || strings.TrimSpace(recorder.Body.String()) != want {
		t.Fatalf("got %d %s", recorder.Code, recorder.Body)
	}
}

func TestAskReportsFailures(t *testing.T) {
	const valid = `{"question":"탄핵"}`
	tests := map[string]struct {
		body   string
		asker  askFunc
		status int
		code   string
	}{
		"malformed body": {`{`, nil, http.StatusBadRequest, "invalid_request"},
		"blank question": {`{"question":" "}`, nil, http.StatusBadRequest, "invalid_question"},
		"long question":  {fmt.Sprintf(`{"question":%q}`, strings.Repeat("가", 501)), nil, http.StatusBadRequest, "invalid_question"},
		"search down":    {valid, fail(fmt.Errorf("%w: refused by 10.0.0.1", ask.ErrSearch)), http.StatusBadGateway, "retrieval_unavailable"},
		"model down":     {valid, fail(errors.New("call OpenAI at 10.0.0.1")), http.StatusBadGateway, "llm_unavailable"},
		"no API key":     {valid, fail(llm.ErrNotConfigured), http.StatusBadGateway, "llm_unavailable"},
		"model refused":  {valid, fail(fmt.Errorf("draft answer: %w", llm.ErrRefused)), http.StatusBadGateway, "llm_refused"},
		"took too long": {valid, func(ctx context.Context, _ string) (ask.Answer, error) {
			<-ctx.Done()
			return ask.Answer{}, fmt.Errorf("%w: %w", ask.ErrSearch, ctx.Err())
		}, http.StatusGatewayTimeout, "timeout"},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			recorder := post(t, test.asker, test.body)

			var response errorResponse
			if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
				t.Fatal(err)
			}
			if recorder.Code != test.status || response.Error.Code != test.code || response.Error.Message == "" {
				t.Errorf("got %d %+v, want %d %s", recorder.Code, response.Error, test.status, test.code)
			}
			if strings.Contains(recorder.Body.String(), "10.0.0.1") {
				t.Error("response leaks the internal error")
			}
		})
	}
}

func TestHealth(t *testing.T) {
	recorder := httptest.NewRecorder()
	New(nil, time.Second, slog.New(slog.DiscardHandler)).ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/health", nil))

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d", recorder.Code)
	}
}
