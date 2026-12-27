// Package ask answers questions with citations to the provisions that support them.
package ask

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/tkhwang/tkhwang-legal-agent/harness/internal/llm"
	"github.com/tkhwang/tkhwang-legal-agent/harness/internal/retrieval"
)

// ErrSearch marks failures of the search service, as opposed to the model.
var ErrSearch = errors.New("search failed")

// Searcher finds the provisions relevant to a question.
type Searcher interface {
	Search(ctx context.Context, query string) ([]retrieval.Hit, error)
}

// maxQueryRunes is the longest query the search service accepts.
const maxQueryRunes = 500

// Model turns questions into search terms and drafts answers from sources.
type Model interface {
	SearchTerms(ctx context.Context, question string) ([]string, error)
	Answer(ctx context.Context, question string, sources []llm.Source) (llm.Draft, error)
}

// Answer is a verified answer. Without evidence for one, both fields are empty.
type Answer struct {
	Sentences []llm.Sentence
	// Provisions are the cited provisions in the order they are first cited.
	Provisions []retrieval.Hit
}

// Service answers questions.
type Service struct {
	searcher Searcher
	model    Model
}

func New(searcher Searcher, model Model) *Service {
	return &Service{searcher: searcher, model: model}
}

// Ask searches for provisions and answers question from them.
func (s *Service) Ask(ctx context.Context, question string) (Answer, error) {
	terms, err := s.model.SearchTerms(ctx, question)
	if err != nil {
		return Answer{}, fmt.Errorf("make search terms: %w", err)
	}
	hits, err := s.searcher.Search(ctx, searchQuery(question, terms))
	if err != nil {
		return Answer{}, fmt.Errorf("%w: %w", ErrSearch, err)
	}
	if len(hits) == 0 {
		return Answer{}, nil
	}
	draft, err := s.model.Answer(ctx, question, toSources(hits))
	if err != nil {
		return Answer{}, fmt.Errorf("draft answer: %w", err)
	}
	if !draft.Answerable {
		return Answer{}, nil
	}
	return verify(draft, hits), nil
}

// searchQuery adds terms to question, because everyday words often differ from the words of the law.
// Terms come first so that a long question cannot push them out.
func searchQuery(question string, terms []string) string {
	query := []rune(strings.Join(append(slices.Clone(terms), question), " "))
	return string(query[:min(len(query), maxQueryRunes)])
}

// verify removes citations to provisions that were not found by the search.
// An answer left without any citation is dropped as a whole.
func verify(draft llm.Draft, hits []retrieval.Hit) Answer {
	var answer Answer
	for _, sentence := range draft.Sentences {
		text := strings.TrimSpace(sentence.Text)
		if text == "" {
			continue
		}
		citations := []string{}
		for _, id := range sentence.Citations {
			found := slices.IndexFunc(hits, func(hit retrieval.Hit) bool { return hit.ID == id })
			if found < 0 || slices.Contains(citations, id) {
				continue
			}
			citations = append(citations, id)
			if !slices.ContainsFunc(answer.Provisions, func(hit retrieval.Hit) bool { return hit.ID == id }) {
				answer.Provisions = append(answer.Provisions, hits[found])
			}
		}
		answer.Sentences = append(answer.Sentences, llm.Sentence{Text: text, Citations: citations})
	}
	if len(answer.Provisions) == 0 {
		return Answer{}
	}
	return answer
}

func toSources(hits []retrieval.Hit) []llm.Source {
	sources := make([]llm.Source, len(hits))
	for i, hit := range hits {
		lines := appendTexts([]string{hit.Text}, hit.Units)
		sources[i] = llm.Source{
			ID:    hit.ID,
			Title: hit.LawTitle + " " + hit.Label,
			Text:  strings.TrimSpace(strings.Join(lines, "\n")),
		}
	}
	return sources
}

func appendTexts(lines []string, units []retrieval.Unit) []string {
	for _, unit := range units {
		lines = appendTexts(append(lines, unit.Text), unit.Units)
	}
	return lines
}
