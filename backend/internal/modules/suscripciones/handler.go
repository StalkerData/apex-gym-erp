package suscripciones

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

func (h *Handler) ListSuscripciones(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	estado := q.Get("estado")
	var estadoPtr *string
	if estado != "" {
		estadoPtr = &estado
	}

	var clienteIDPtr *int64
	if cStr := q.Get("cliente_id"); cStr != "" {
		if id, err := strconv.ParseInt(cStr, 10, 64); err == nil {
			clienteIDPtr = &id
		}
	}

	subs, err := h.service.ListSuscripciones(r.Context(), estadoPtr, clienteIDPtr, 50, 0)
	if err != nil {
		httputil.WriteError(w, r, err)
		return
	}
	httputil.JSON(w, r, http.StatusOK, subs)
}

func (h *Handler) GetSuscripcionByID(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		httputil.WriteError(w, r, httputil.BadRequest("ID de suscripción inválido"))
		return
	}

	sub, err := h.service.GetSuscripcionByID(r.Context(), id)
	if err != nil {
		httputil.WriteError(w, r, err)
		return
	}
	httputil.JSON(w, r, http.StatusOK, sub)
}

func (h *Handler) CreateSuscripcion(w http.ResponseWriter, r *http.Request) {
	authorID, _ := middleware.GetUserID(r.Context())
	authorRol, _ := middleware.GetRolCodigoFromContext(r.Context())

	var req CreateSuscripcionRequest
	if err := httputil.DecodeJSON(r, &req); err != nil {
		httputil.WriteError(w, r, err)
		return
	}
	if err := httputil.ValidateStruct(&req); err != nil {
		httputil.WriteError(w, r, httputil.BadRequest("Validación fallida", err))
		return
	}

	sub, err := h.service.CreateSuscripcion(r.Context(), authorID, authorRol, req)
	if err != nil {
		httputil.WriteError(w, r, err)
		return
	}
	httputil.JSON(w, r, http.StatusCreated, sub)
}

func (h *Handler) RenovarSuscripcion(w http.ResponseWriter, r *http.Request) {
	authorID, _ := middleware.GetUserID(r.Context())
	authorRol, _ := middleware.GetRolCodigoFromContext(r.Context())

	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		httputil.WriteError(w, r, httputil.BadRequest("ID de suscripción inválido"))
		return
	}

	var req RenovarSuscripcionRequest
	_ = httputil.DecodeJSON(r, &req)

	sub, err := h.service.RenovarSuscripcion(r.Context(), authorID, authorRol, id, req)
	if err != nil {
		httputil.WriteError(w, r, err)
		return
	}
	httputil.JSON(w, r, http.StatusOK, sub)
}

func (h *Handler) UpdateEstado(w http.ResponseWriter, r *http.Request) {
	authorID, _ := middleware.GetUserID(r.Context())
	authorRol, _ := middleware.GetRolCodigoFromContext(r.Context())

	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		httputil.WriteError(w, r, httputil.BadRequest("ID de suscripción inválido"))
		return
	}

	var req UpdateSuscripcionEstadoRequest
	if err := httputil.DecodeJSON(r, &req); err != nil {
		httputil.WriteError(w, r, err)
		return
	}
	if err := httputil.ValidateStruct(&req); err != nil {
		httputil.WriteError(w, r, httputil.BadRequest("Validación fallida", err))
		return
	}

	if err := h.service.UpdateEstado(r.Context(), authorID, authorRol, id, req.Estado); err != nil {
		httputil.WriteError(w, r, err)
		return
	}
	httputil.JSON(w, r, http.StatusOK, map[string]string{"message": "Estado de suscripción actualizado"})
}
