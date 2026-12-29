package configuracion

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

func (h *Handler) GetNegocio(w http.ResponseWriter, r *http.Request) {
	res, err := h.service.GetNegocio(r.Context())
	if err != nil {
		httputil.WriteError(w, r, httputil.Internal(err))
		return
	}
	httputil.JSON(w, r, http.StatusOK, res)
}

func (h *Handler) UpdateNegocio(w http.ResponseWriter, r *http.Request) {
	authorID, _ := middleware.GetUserID(r.Context())
	authorRol, _ := middleware.GetRolCodigoFromContext(r.Context())

	var req UpdateNegocioRequest
	if err := httputil.DecodeJSON(r, &req); err != nil {
		httputil.WriteError(w, r, err)
		return
	}

	if err := httputil.ValidateStruct(&req); err != nil {
		httputil.WriteError(w, r, httputil.BadRequest("Validación fallida", err))
		return
	}

	if err := h.service.UpdateNegocio(r.Context(), authorID, authorRol, req); err != nil {
		httputil.WriteError(w, r, err)
		return
	}

	httputil.JSON(w, r, http.StatusOK, map[string]string{"message": "Configuración del negocio actualizada"})
}

func (h *Handler) UploadLogo(w http.ResponseWriter, r *http.Request) {
	authorID, _ := middleware.GetUserID(r.Context())
	authorRol, _ := middleware.GetRolCodigoFromContext(r.Context())

	if err := r.ParseMultipartForm(3 << 20); err != nil {
		httputil.WriteError(w, r, httputil.BadRequest("Error procesando formulario multipart"))
		return
	}

	file, header, err := r.FormFile("logo")
	if err != nil {
		httputil.WriteError(w, r, httputil.BadRequest("Archivo 'logo' requerido"))
		return
	}
	defer func() {
		_ = file.Close()
	}()

	logoURL, err := h.service.UploadLogo(r.Context(), authorID, authorRol, file, header)
	if err != nil {
		httputil.WriteError(w, r, err)
		return
	}

	httputil.JSON(w, r, http.StatusOK, map[string]string{"logo_url": logoURL})
}

func (h *Handler) ListParametros(w http.ResponseWriter, r *http.Request) {
	params, err := h.service.ListParametros(r.Context())
	if err != nil {
		httputil.WriteError(w, r, httputil.Internal(err))
		return
	}
	httputil.JSON(w, r, http.StatusOK, params)
}

func (h *Handler) UpsertParametro(w http.ResponseWriter, r *http.Request) {
	authorID, _ := middleware.GetUserID(r.Context())
	authorRol, _ := middleware.GetRolCodigoFromContext(r.Context())

	var req UpsertParametroRequest
	if err := httputil.DecodeJSON(r, &req); err != nil {
		httputil.WriteError(w, r, err)
		return
	}

	if err := httputil.ValidateStruct(&req); err != nil {
		httputil.WriteError(w, r, httputil.BadRequest("Validación fallida", err))
		return
	}

	if err := h.service.UpsertParametro(r.Context(), authorID, authorRol, req); err != nil {
		httputil.WriteError(w, r, err)
		return
	}

	httputil.JSON(w, r, http.StatusCreated, map[string]string{"message": "Parámetro guardado exitosamente"})
}
