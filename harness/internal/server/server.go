// Package server serves the web API defined in contracts/harness.openapi.yaml.
package server

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/tkhwang/tkhwang-legal-agent/harness/internal/ask"
	"github.com/tkhwang/tkhwang-legal-agent/harness/internal/llm"
	"github.com/tkhwang/tkhwang-legal-agent/harness/internal/retrieval"
)

const (
	maxQuestionRunes = 500
	maxBodyBytes     = 16 << 10
)

// Asker answers a question from provisions.
type Asker interface {
	Ask(ctx context.Context, question string) (ask.Answer, error)
}

type askRequest struct {
	Question string `json:"question"`
}

const (
	statusAnswered   = "answered"
	statusNoEvidence = "no_evidence"
)

type askResponse struct {
	Status     string      `json:"status"`
	Sentences  []sentence  `json:"sentences"`
	Provisions []provision `json:"provisions"`
}

type sentence struct {
	Text      string   `json:"text"`
	Citations []string `json:"citations"`
}

type provision struct {
	ID            string `json:"id"`
	LawTitle      string `json:"law_title"`
	Label         string `json:"label"`
	Heading       string `json:"heading"`
	EffectiveDate string `json:"effective_date"`
	Source        string `json:"source"`
	Text          string `json:"text"`
	Units         []unit `json:"units"`
}

type unit struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	Text  string `json:"text"`
	Units []unit `json:"units"`
}

type errorResponse struct {
	Error apiError `json:"error"`
}

type apiError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type handler struct {
	asker   Asker
	timeout time.Duration
	log     *slog.Logger
}

// New returns the API handler. A question that takes longer than timeout fails.
func New(asker Asker, timeout time.Duration, log *slog.Logger) http.Handler {
	h := &handler{asker: asker, timeout: timeout, log: log}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", h.health)
	mux.HandleFunc("POST /api/ask", h.ask)
	return mux
}

func (h *handler) health(w http.ResponseWriter, _ *http.Request) {
	h.writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *handler) ask(w http.ResponseWriter, r *http.Request) {
	var req askRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes)).Decode(&req); err != nil {
		h.writeError(w, http.StatusBadRequest, "invalid_request", "요청 형식이 올바르지 않습니다.")
		return
	}
	question := strings.TrimSpace(req.Question)
	if question == "" || utf8.RuneCountInString(question) > maxQuestionRunes {
		h.writeError(w, http.StatusBadRequest, "invalid_question", "질문은 1자 이상 500자 이하로 입력해 주세요.")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), h.timeout)
	defer cancel()
	answer, err := h.asker.Ask(ctx, question)
	if err != nil {
		h.log.Error("ask failed", "error", err)
		h.writeAskError(w, err)
		return
	}
	h.writeJSON(w, http.StatusOK, toResponse(answer))
}

func (h *handler) writeAskError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		h.writeError(w, http.StatusGatewayTimeout, "timeout", "시간이 너무 오래 걸려 중단했습니다. 다시 시도해 주세요.")
	case errors.Is(err, ask.ErrSearch):
		h.writeError(w, http.StatusBadGateway, "retrieval_unavailable", "조문 검색 서비스에 연결하지 못했습니다. 잠시 후 다시 시도해 주세요.")
	case errors.Is(err, llm.ErrRefused):
		h.writeError(w, http.StatusBadGateway, "llm_refused", "AI가 이 질문에 답변하기를 거부했습니다. 질문을 바꿔 보세요.")
	default:
		h.writeError(w, http.StatusBadGateway, "llm_unavailable", "AI 답변을 만들지 못했습니다. 잠시 후 다시 시도해 주세요.")
	}
}

func (h *handler) writeError(w http.ResponseWriter, status int, code, message string) {
	h.writeJSON(w, status, errorResponse{Error: apiError{Code: code, Message: message}})
}

func (h *handler) writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		h.log.Error("write response", "error", err)
	}
}

func toResponse(answer ask.Answer) askResponse {
	status := statusAnswered
	if len(answer.Sentences) == 0 {
		status = statusNoEvidence
	}
	sentences := make([]sentence, len(answer.Sentences))
	for i, s := range answer.Sentences {
		sentences[i] = sentence{Text: s.Text, Citations: s.Citations}
	}
	return askResponse{Status: status, Sentences: sentences, Provisions: toProvisions(answer.Provisions)}
}

func toProvisions(hits []retrieval.Hit) []provision {
	provisions := make([]provision, len(hits))
	for i, hit := range hits {
		provisions[i] = provision{
			ID:            hit.ID,
			LawTitle:      hit.LawTitle,
			Label:         hit.Label,
			Heading:       hit.Heading,
			EffectiveDate: hit.EffectiveDate,
			Source:        hit.Source,
			Text:          hit.Text,
			Units:         toUnits(hit.Units),
		}
	}
	return provisions
}

func toUnits(units []retrieval.Unit) []unit {
	converted := make([]unit, len(units))
	for i, u := range units {
		converted[i] = unit{ID: u.ID, Label: u.Label, Text: u.Text, Units: toUnits(u.Units)}
	}
	return converted
}
