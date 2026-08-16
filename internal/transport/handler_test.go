package transport

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/1260124186-cc/tool-library-service-20260816/internal/service"
	"github.com/1260124186-cc/tool-library-service-20260816/internal/store"
)

func TestHandlerHealthAndLoanFlow(t *testing.T) {
	repo := store.NewMemoryRepository()
	handler := NewHandler(service.NewLoanService(repo), service.NewToolService(repo))

	health := httptest.NewRecorder()
	handler.ServeHTTP(health, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if health.Code != http.StatusOK {
		t.Fatalf("health status = %d", health.Code)
	}

	body := bytes.NewBufferString(`{"member_id":"member-001","tool_id":"tool-drill","days":4}`)
	loan := httptest.NewRecorder()
	handler.ServeHTTP(loan, httptest.NewRequest(http.MethodPost, "/loans", body))
	if loan.Code != http.StatusCreated {
		t.Fatalf("loan status = %d, body=%s", loan.Code, loan.Body.String())
	}

	availability := httptest.NewRecorder()
	handler.ServeHTTP(availability, httptest.NewRequest(http.MethodGet, "/tools/tool-drill/availability", nil))
	if availability.Code != http.StatusOK || !bytes.Contains(availability.Body.Bytes(), []byte(`"available":false`)) {
		t.Fatalf("availability response = %d %s", availability.Code, availability.Body.String())
	}
}
