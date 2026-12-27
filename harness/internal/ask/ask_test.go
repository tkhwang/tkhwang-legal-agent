package ask

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/tkhwang/tkhwang-legal-agent/harness/internal/llm"
	"github.com/tkhwang/tkhwang-legal-agent/harness/internal/retrieval"
)

type fakeSearch struct {
	hits  []retrieval.Hit
	err   error
	query *string
}

func (f fakeSearch) Search(_ context.Context, query string) ([]retrieval.Hit, error) {
	if f.query != nil {
		*f.query = query
	}
	return f.hits, f.err
}

type fakeModel struct {
	draft   llm.Draft
	err     error
	calls   int
	sources []llm.Source

	terms    []string
	termsErr error
}

func (f *fakeModel) SearchTerms(context.Context, string) ([]string, error) {
	return f.terms, f.termsErr
}

func (f *fakeModel) Answer(_ context.Context, _ string, sources []llm.Source) (llm.Draft, error) {
	f.calls++
	f.sources = sources
	return f.draft, f.err
}

var hits = []retrieval.Hit{
	{ID: "constitution:65", LawTitle: "대한민국헌법", Label: "제65조", Units: []retrieval.Unit{
		{Text: "①첫째 항", Units: []retrieval.Unit{{Text: "1. 첫째 호"}}},
		{Text: "②둘째 항"},
	}},
	{ID: "constitution:111", LawTitle: "대한민국헌법", Label: "제111조", Text: "본문"},
	{ID: "constitution:68", LawTitle: "대한민국헌법", Label: "제68조", Text: "본문"},
}

func TestAskKeepsOnlyCitationsFoundBySearch(t *testing.T) {
	model := &fakeModel{draft: llm.Draft{Answerable: true, Sentences: []llm.Sentence{
		{Text: " 첫 문장 ", Citations: []string{"constitution:111", "constitution:999", "constitution:111"}},
		{Text: "둘째 문장", Citations: []string{"constitution:65", "constitution:111"}},
		{Text: "셋째 문장", Citations: []string{"constitution:999"}},
		{Text: "  ", Citations: []string{"constitution:68"}},
	}}}

	answer, err := New(fakeSearch{hits: hits}, model).Ask(t.Context(), "질문")
	if err != nil {
		t.Fatal(err)
	}
	want := Answer{
		Sentences: []llm.Sentence{
			{Text: "첫 문장", Citations: []string{"constitution:111"}},
			{Text: "둘째 문장", Citations: []string{"constitution:65", "constitution:111"}},
			{Text: "셋째 문장", Citations: []string{}},
		},
		Provisions: []retrieval.Hit{hits[1], hits[0]},
	}
	if !reflect.DeepEqual(answer, want) {
		t.Errorf("answer = %+v\nwant %+v", answer, want)
	}
}

func TestAskGivesTheModelTheWholeText(t *testing.T) {
	model := &fakeModel{}
	if _, err := New(fakeSearch{hits: hits[:1]}, model).Ask(t.Context(), "질문"); err != nil {
		t.Fatal(err)
	}
	want := []llm.Source{{ID: "constitution:65", Title: "대한민국헌법 제65조", Text: "①첫째 항\n1. 첫째 호\n②둘째 항"}}
	if !reflect.DeepEqual(model.sources, want) {
		t.Errorf("sources = %+v, want %+v", model.sources, want)
	}
}

func TestAskSearchesWithTermsAndTheQuestion(t *testing.T) {
	long := strings.Repeat("가", maxQueryRunes)
	tests := map[string]struct {
		question string
		terms    []string
		want     string
	}{
		"terms are added":       {"대통령은 2번 할 수 있어?", []string{"중임", "임기"}, "중임 임기 대통령은 2번 할 수 있어?"},
		"no terms":              {"질문", nil, "질문"},
		"question is shortened": {long, []string{"중임"}, "중임 " + strings.Repeat("가", maxQueryRunes-3)},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			var query string
			if _, err := New(fakeSearch{query: &query}, &fakeModel{terms: test.terms}).Ask(t.Context(), test.question); err != nil {
				t.Fatal(err)
			}
			if query != test.want {
				t.Errorf("query = %q, want %q", query, test.want)
			}
		})
	}
}

func TestAskWithoutEvidenceReturnsNoSentences(t *testing.T) {
	cited := []llm.Sentence{{Text: "문장", Citations: []string{"constitution:65"}}}
	tests := map[string]struct {
		hits  []retrieval.Hit
		draft llm.Draft
		calls int
	}{
		"nothing found":        {nil, llm.Draft{Answerable: true, Sentences: cited}, 0},
		"model cannot answer":  {hits, llm.Draft{Answerable: false, Sentences: cited}, 1},
		"only false citations": {hits, llm.Draft{Answerable: true, Sentences: []llm.Sentence{{Text: "문장", Citations: []string{"constitution:999"}}}}, 1},
		"no citations":         {hits, llm.Draft{Answerable: true, Sentences: []llm.Sentence{{Text: "문장"}}}, 1},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			model := &fakeModel{draft: test.draft}
			answer, err := New(fakeSearch{hits: test.hits}, model).Ask(t.Context(), "질문")
			if err != nil {
				t.Fatal(err)
			}
			if len(answer.Sentences) != 0 || len(answer.Provisions) != 0 {
				t.Errorf("answer = %+v, want none", answer)
			}
			if model.calls != test.calls {
				t.Errorf("model calls = %d, want %d", model.calls, test.calls)
			}
		})
	}
}

func TestAskSeparatesSearchAndModelFailures(t *testing.T) {
	cause := errors.New("cause")

	_, err := New(fakeSearch{err: cause}, &fakeModel{}).Ask(t.Context(), "질문")
	if !errors.Is(err, ErrSearch) || !errors.Is(err, cause) {
		t.Errorf("search failure = %v", err)
	}
	_, err = New(fakeSearch{hits: hits}, &fakeModel{err: llm.ErrRefused}).Ask(t.Context(), "질문")
	if errors.Is(err, ErrSearch) || !errors.Is(err, llm.ErrRefused) {
		t.Errorf("model failure = %v", err)
	}
	_, err = New(fakeSearch{hits: hits}, &fakeModel{termsErr: cause}).Ask(t.Context(), "질문")
	if errors.Is(err, ErrSearch) || !errors.Is(err, cause) {
		t.Errorf("search terms failure = %v", err)
	}
}
