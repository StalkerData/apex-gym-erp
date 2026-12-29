package informes

import (
	"net/http"

	"github.com/apex-gym-erp/backend/internal/platform/httputil"
	"github.com/apex-gym-erp/backend/internal/platform/middleware"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) GetResumen(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		httputil.WriteError(w, r, httputil.Unauthorized("No autenticado"))
		return
	}

	rolCodigo, ok := middleware.GetRolCodigoFromContext(r.Context())
	if !ok {
		httputil.WriteError(w, r, httputil.Unauthorized("Rol no identificado en sesión"))
		return
	}

	resp, err := h.service.GetResumen(r.Context(), userID, rolCodigo)
	if err != nil {
		httputil.WriteError(w, r, err)
		return
	}

	httputil.JSON(w, r, http.StatusOK, resp)
}
