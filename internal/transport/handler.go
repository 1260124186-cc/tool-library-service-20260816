package transport

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/1260124186-cc/tool-library-service-20260816/internal/domain"
	"github.com/1260124186-cc/tool-library-service-20260816/internal/service"
)

type Handler struct {
	loans *service.LoanService
	tools http.Handler
}

func NewHandler(loans *service.LoanService, tools *service.ToolService) http.Handler {
	h := &Handler{loans: loans, tools: toolAvailabilityHandler(tools)}
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", h.health)
	mux.HandleFunc("/loans", h.loansEndpoint)
	mux.HandleFunc("/returns", h.returnsEndpoint)
	mux.HandleFunc("/members/", h.memberEndpoint)
	mux.HandleFunc("/tools/", h.toolEndpoint)
	mux.HandleFunc("/reports/daily", h.dailyReport)
	return mux
}

func (h *Handler) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handler) loansEndpoint(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, errors.New("method not allowed"))
		return
	}
	var req domain.LoanRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	loan, err := h.loans.CreateLoan(r.Context(), req)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, loan)
}

func (h *Handler) returnsEndpoint(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, errors.New("method not allowed"))
		return
	}
	var req domain.ReturnRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	loan, err := h.loans.ReturnLoan(r.Context(), req.LoanID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, loan)
}

func (h *Handler) memberEndpoint(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/members/")
	if !strings.HasSuffix(id, "/summary") {
		writeError(w, http.StatusNotFound, domain.ErrMemberNotFound)
		return
	}
	id = strings.TrimSuffix(id, "/summary")
	summary, err := h.loans.MemberSummary(r.Context(), id)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, summary)
}

func (h *Handler) toolEndpoint(w http.ResponseWriter, r *http.Request) {
	h.tools.ServeHTTP(w, r)
}

func (h *Handler) dailyReport(w http.ResponseWriter, r *http.Request) {
	date := r.URL.Query().Get("date")
	day, err := time.Parse("2006-01-02", date)
	if err != nil {
		writeError(w, http.StatusBadRequest, errors.New("date must use YYYY-MM-DD"))
		return
	}
	report, err := h.loans.DailyActivity(r.Context(), day)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, report)
}

func writeDomainError(w http.ResponseWriter, err error) {
	status := http.StatusBadRequest
	switch {
	case errors.Is(err, domain.ErrMemberNotFound), errors.Is(err, domain.ErrToolNotFound), errors.Is(err, domain.ErrLoanNotFound):
		status = http.StatusNotFound
	case errors.Is(err, domain.ErrToolUnavailable), errors.Is(err, domain.ErrLoanAlreadyEnded):
		status = http.StatusConflict
	}
	writeError(w, status, err)
}

func writeError(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, map[string]string{"error": err.Error()})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
