package clientes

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

func (h *Handler) ListClients(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	var activo *bool
	if val := q.Get("activo"); val != "" {
		b := val == "true"
		activo = &b
	}
	busqueda := q.Get("busqueda")
	var busquedaPtr *string
	if busqueda != "" {
		busquedaPtr = &busqueda
	}

	var limite int32 = 50
	if lVal := q.Get("limite"); lVal != "" {
		if parsed, err := strconv.Atoi(lVal); err == nil && parsed > 0 {
			limite = int32(parsed)
		}
	}
	var desplazamiento int32 = 0
	if dVal := q.Get("desplazamiento"); dVal != "" {
		if parsed, err := strconv.Atoi(dVal); err == nil && parsed >= 0 {
			desplazamiento = int32(parsed)
		}
	}

	clients, err := h.service.ListClients(r.Context(), activo, busquedaPtr, limite, desplazamiento)
	if err != nil {
		httputil.WriteError(w, r, err)
		return
	}
	httputil.JSON(w, r, http.StatusOK, clients)
}

func (h *Handler) GetClientByID(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		httputil.WriteError(w, r, httputil.BadRequest("ID de cliente inválido"))
		return
	}

	client, err := h.service.GetClientByID(r.Context(), id)
	if err != nil {
		httputil.WriteError(w, r, err)
		return
	}
	httputil.JSON(w, r, http.StatusOK, client)
}

func (h *Handler) CreateClient(w http.ResponseWriter, r *http.Request) {
	authorID, _ := middleware.GetUserID(r.Context())
	authorRol, _ := middleware.GetRolCodigoFromContext(r.Context())

	var req CreateClientRequest
	if err := httputil.DecodeJSON(r, &req); err != nil {
		httputil.WriteError(w, r, err)
		return
	}
	if err := httputil.ValidateStruct(&req); err != nil {
		httputil.WriteError(w, r, httputil.BadRequest("Validación fallida", err))
		return
	}

	client, err := h.service.CreateClient(r.Context(), authorID, authorRol, req)
	if err != nil {
		httputil.WriteError(w, r, err)
		return
	}
	httputil.JSON(w, r, http.StatusCreated, client)
}

func (h *Handler) UpdateClient(w http.ResponseWriter, r *http.Request) {
	authorID, _ := middleware.GetUserID(r.Context())
	authorRol, _ := middleware.GetRolCodigoFromContext(r.Context())

	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		httputil.WriteError(w, r, httputil.BadRequest("ID de cliente inválido"))
		return
	}

	var req UpdateClientRequest
	if err := httputil.DecodeJSON(r, &req); err != nil {
		httputil.WriteError(w, r, err)
		return
	}
	if err := httputil.ValidateStruct(&req); err != nil {
		httputil.WriteError(w, r, httputil.BadRequest("Validación fallida", err))
		return
	}

	if err := h.service.UpdateClient(r.Context(), authorID, authorRol, id, req); err != nil {
		httputil.WriteError(w, r, err)
		return
	}
	httputil.JSON(w, r, http.StatusOK, map[string]string{"message": "Cliente actualizado exitosamente"})
}

func (h *Handler) ToggleClientStatus(w http.ResponseWriter, r *http.Request) {
	authorID, _ := middleware.GetUserID(r.Context())
	authorRol, _ := middleware.GetRolCodigoFromContext(r.Context())

	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		httputil.WriteError(w, r, httputil.BadRequest("ID de cliente inválido"))
		return
	}

	var req ToggleClientStatusRequest
	if err := httputil.DecodeJSON(r, &req); err != nil {
		httputil.WriteError(w, r, err)
		return
	}

	if err := h.service.ToggleClientActive(r.Context(), authorID, authorRol, id, req.Activo); err != nil {
		httputil.WriteError(w, r, err)
		return
	}
	httputil.JSON(w, r, http.StatusOK, map[string]string{"message": "Estado de cliente actualizado"})
}

func (h *Handler) UploadPhoto(w http.ResponseWriter, r *http.Request) {
	authorID, _ := middleware.GetUserID(r.Context())
	authorRol, _ := middleware.GetRolCodigoFromContext(r.Context())

	idStr := chi.URLParam(r, "id")
	clientID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		httputil.WriteError(w, r, httputil.BadRequest("ID de cliente inválido"))
		return
	}

	if err := r.ParseMultipartForm(5 << 20); err != nil {
		httputil.WriteError(w, r, httputil.BadRequest("Error procesando formulario multipart"))
		return
	}

	file, header, err := r.FormFile("foto")
	if err != nil {
		httputil.WriteError(w, r, httputil.BadRequest("Archivo 'foto' requerido"))
		return
	}
	defer func() {
		_ = file.Close()
	}()

	fotoURL, err := h.service.UploadClientPhoto(r.Context(), authorID, authorRol, clientID, file, header)
	if err != nil {
		httputil.WriteError(w, r, err)
		return
	}

	httputil.JSON(w, r, http.StatusOK, map[string]string{"foto_url": fotoURL})
}
