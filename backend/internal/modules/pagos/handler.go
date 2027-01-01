package pagos

import (
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"github.com/apex-gym-erp/backend/internal/platform/httputil"
	"github.com/apex-gym-erp/backend/internal/platform/middleware"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) GetCajaActual(w http.ResponseWriter, r *http.Request) {
	authorRol, _ := middleware.GetRolCodigoFromContext(r.Context())
	caja, err := h.service.GetCajaActual(r.Context(), authorRol)
	if err != nil {
		httputil.WriteError(w, r, err)
		return
	}
	httputil.JSON(w, r, http.StatusOK, caja)
}

func (h *Handler) AbrirCaja(w http.ResponseWriter, r *http.Request) {
	authorID, _ := middleware.GetUserID(r.Context())
	authorRol, _ := middleware.GetRolCodigoFromContext(r.Context())

	var req AperturaCajaRequest
	if err := httputil.DecodeJSON(r, &req); err != nil {
		httputil.WriteError(w, r, err)
		return
	}
	if err := httputil.ValidateStruct(&req); err != nil {
		httputil.WriteError(w, r, httputil.BadRequest("Validación fallida", err))
		return
	}

	caja, err := h.service.AbrirCaja(r.Context(), authorID, authorRol, req)
	if err != nil {
		httputil.WriteError(w, r, err)
		return
	}
	httputil.JSON(w, r, http.StatusCreated, caja)
}

func (h *Handler) GetArqueo(w http.ResponseWriter, r *http.Request) {
	authorRol, _ := middleware.GetRolCodigoFromContext(r.Context())
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		httputil.WriteError(w, r, httputil.BadRequest("ID de turno de caja inválido"))
		return
	}

	arqueo, err := h.service.GetArqueo(r.Context(), authorRol, id)
	if err != nil {
		httputil.WriteError(w, r, err)
		return
	}
	httputil.JSON(w, r, http.StatusOK, arqueo)
}

func (h *Handler) CerrarCaja(w http.ResponseWriter, r *http.Request) {
	authorID, _ := middleware.GetUserID(r.Context())
	authorRol, _ := middleware.GetRolCodigoFromContext(r.Context())

	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		httputil.WriteError(w, r, httputil.BadRequest("ID de turno de caja inválido"))
		return
	}

	var req CierreCajaRequest
	if err := httputil.DecodeJSON(r, &req); err != nil {
		httputil.WriteError(w, r, err)
		return
	}
	if err := httputil.ValidateStruct(&req); err != nil {
		httputil.WriteError(w, r, httputil.BadRequest("Validación fallida", err))
		return
	}

	caja, err := h.service.CerrarCaja(r.Context(), authorID, authorRol, id, req)
	if err != nil {
		httputil.WriteError(w, r, err)
		return
	}
	httputil.JSON(w, r, http.StatusOK, caja)
}
