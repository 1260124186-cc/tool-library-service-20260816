package transport

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/1260124186-cc/tool-library-service-20260816/internal/domain"
)

func toolAvailabilityHandler(reader interface {
	ToolAvailability(context.Context, string) (domain.Tool, error)
}) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := strings.TrimPrefix(r.URL.Path, "/tools/")
		id = strings.TrimSuffix(id, "/availability")
		tool, err := reader.ToolAvailability(r.Context(), id)
		if err != nil {
			if errors.Is(err, domain.ErrToolNotFound) {
				writeDomainError(w, err)
				return
			}
			writeError(w, http.StatusInternalServerError, err)
			return
		}
		writeJSON(w, http.StatusOK, tool)
	})
}
