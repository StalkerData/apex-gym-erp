package catalogo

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

func (h *Handler) ListDisciplinas(w http.ResponseWriter, r *http.Request) {
	soloActivas := r.URL.Query().Get("solo_activas") == "true"
	disciplinas, err := h.service.ListDisciplinas(r.Context(), soloActivas)
	if err != nil {
		httputil.WriteError(w, r, err)
		return
	}
	httputil.JSON(w, r, http.StatusOK, disciplinas)
}

func (h *Handler) CreateDisciplina(w http.ResponseWriter, r *http.Request) {
	authorID, _ := middleware.GetUserID(r.Context())
	authorRol, _ := middleware.GetRolCodigoFromContext(r.Context())

	var req CreateDisciplinaRequest
	if err := httputil.DecodeJSON(r, &req); err != nil {
		httputil.WriteError(w, r, err)
		return
	}
	if err := httputil.ValidateStruct(&req); err != nil {
		httputil.WriteError(w, r, httputil.BadRequest("Validación fallida", err))
		return
	}

	disc, err := h.service.CreateDisciplina(r.Context(), authorID, authorRol, req)
	if err != nil {
		httputil.WriteError(w, r, err)
		return
	}
	httputil.JSON(w, r, http.StatusCreated, disc)
}

func (h *Handler) UpdateDisciplina(w http.ResponseWriter, r *http.Request) {
	authorID, _ := middleware.GetUserID(r.Context())
	authorRol, _ := middleware.GetRolCodigoFromContext(r.Context())

	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		httputil.WriteError(w, r, httputil.BadRequest("ID de disciplina inválido"))
		return
	}

	var req UpdateDisciplinaRequest
	if err := httputil.DecodeJSON(r, &req); err != nil {
		httputil.WriteError(w, r, err)
		return
	}
	if err := httputil.ValidateStruct(&req); err != nil {
		httputil.WriteError(w, r, httputil.BadRequest("Validación fallida", err))
		return
	}

	if err := h.service.UpdateDisciplina(r.Context(), authorID, authorRol, id, req); err != nil {
		httputil.WriteError(w, r, err)
		return
	}
	httputil.JSON(w, r, http.StatusOK, map[string]string{"message": "Disciplina actualizada exitosamente"})
}

func (h *Handler) ListPlanes(w http.ResponseWriter, r *http.Request) {
	soloActivos := r.URL.Query().Get("solo_activos") == "true"
	planes, err := h.service.ListPlanes(r.Context(), soloActivos)
	if err != nil {
		httputil.WriteError(w, r, err)
		return
	}
	httputil.JSON(w, r, http.StatusOK, planes)
}

func (h *Handler) CreatePlan(w http.ResponseWriter, r *http.Request) {
	authorID, _ := middleware.GetUserID(r.Context())
	authorRol, _ := middleware.GetRolCodigoFromContext(r.Context())

	var req CreatePlanRequest
	if err := httputil.DecodeJSON(r, &req); err != nil {
		httputil.WriteError(w, r, err)
		return
	}
	if err := httputil.ValidateStruct(&req); err != nil {
		httputil.WriteError(w, r, httputil.BadRequest("Validación fallida", err))
		return
	}

	plan, err := h.service.CreatePlan(r.Context(), authorID, authorRol, req)
	if err != nil {
		httputil.WriteError(w, r, err)
		return
	}
	httputil.JSON(w, r, http.StatusCreated, plan)
}

func (h *Handler) UpdatePlan(w http.ResponseWriter, r *http.Request) {
	authorID, _ := middleware.GetUserID(r.Context())
	authorRol, _ := middleware.GetRolCodigoFromContext(r.Context())

	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		httputil.WriteError(w, r, httputil.BadRequest("ID de plan inválido"))
		return
	}

	var req UpdatePlanRequest
	if err := httputil.DecodeJSON(r, &req); err != nil {
		httputil.WriteError(w, r, err)
		return
	}
	if err := httputil.ValidateStruct(&req); err != nil {
		httputil.WriteError(w, r, httputil.BadRequest("Validación fallida", err))
		return
	}

	if err := h.service.UpdatePlan(r.Context(), authorID, authorRol, id, req); err != nil {
		httputil.WriteError(w, r, err)
		return
	}
	httputil.JSON(w, r, http.StatusOK, map[string]string{"message": "Plan actualizado exitosamente"})
}

func (h *Handler) SchedulePriceHike(w http.ResponseWriter, r *http.Request) {
	authorID, _ := middleware.GetUserID(r.Context())
	authorRol, _ := middleware.GetRolCodigoFromContext(r.Context())

	idStr := chi.URLParam(r, "id")
	planID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		httputil.WriteError(w, r, httputil.BadRequest("ID de plan inválido"))
		return
	}

	var req CreatePriceHistoryRequest
	if err := httputil.DecodeJSON(r, &req); err != nil {
		httputil.WriteError(w, r, err)
		return
	}
	if err := httputil.ValidateStruct(&req); err != nil {
		httputil.WriteError(w, r, httputil.BadRequest("Validación fallida", err))
		return
	}

	hist, err := h.service.SchedulePriceHike(r.Context(), authorID, authorRol, planID, req)
	if err != nil {
		httputil.WriteError(w, r, err)
		return
	}
	httputil.JSON(w, r, http.StatusCreated, hist)
}

func (h *Handler) ListPriceHistory(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	planID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		httputil.WriteError(w, r, httputil.BadRequest("ID de plan inválido"))
		return
	}

	hist, err := h.service.ListPriceHistory(r.Context(), planID)
	if err != nil {
		httputil.WriteError(w, r, err)
		return
	}
	httputil.JSON(w, r, http.StatusOK, hist)
}
