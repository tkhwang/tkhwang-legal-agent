// Package llm drafts answers from provisions with a language model.
package llm

import "errors"

var (
	// ErrNotConfigured means that no API key is set.
	ErrNotConfigured = errors.New("OPENAI_API_KEY is not set")
	// ErrRefused means that the model declined to answer the question.
	ErrRefused = errors.New("model refused to answer")
	// ErrInvalidResponse means that the model's output does not follow the requested format.
	ErrInvalidResponse = errors.New("invalid model response")
)

// Source is a provision the model may use and cite.
type Source struct {
	ID    string
	Title string
	Text  string
}

// Draft is the model's answer. Its citations are not verified.
type Draft struct {
	// Answerable is false when the sources do not contain the answer.
	Answerable bool
	Sentences  []Sentence
}

// Sentence is one sentence of an answer with the IDs of the sources it relies on.
type Sentence struct {
	Text      string   `json:"text"`
	Citations []string `json:"citations"`
}
