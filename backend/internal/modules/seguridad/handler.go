package seguridad

import (
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/apex-gym-erp/backend/internal/platform/httputil"
	"github.com/apex-gym-erp/backend/internal/platform/middleware"
)

type Handler struct {
	service *Service
	env     string
}

func NewHandler(service *Service, env string) *Handler {
	return &Handler{service: service, env: env}
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req LoginRequest
	if err := httputil.DecodeJSON(r, &req); err != nil {
		httputil.WriteError(w, r, err)
		return
	}

	if err := httputil.ValidateStruct(&req); err != nil {
		httputil.WriteError(w, r, httputil.BadRequest("Validación fallida", err))
		return
	}

	token, resp, err := h.service.Login(r.Context(), req.Email, req.Password)
	if err != nil {
		httputil.WriteError(w, r, err)
		return
	}

	isSecure := h.env == "production"
	cookie := http.Cookie{
		Name:     "auth_token",
		Value:    token,
		Path:     "/",
		MaxAge:   86400,
		HttpOnly: true,
		Secure:   isSecure,
		SameSite: http.SameSiteLaxMode,
	}
	http.SetCookie(w, &cookie)

	httputil.JSON(w, r, http.StatusOK, resp)
}

func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	cookie := http.Cookie{
		Name:     "auth_token",
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   h.env == "production",
		SameSite: http.SameSiteLaxMode,
	}
	http.SetCookie(w, &cookie)

	httputil.JSON(w, r, http.StatusOK, map[string]string{"message": "Sesión cerrada exitosamente"})
}

func (h *Handler) GetMe(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		httputil.WriteError(w, r, httputil.Unauthorized("No autenticado"))
		return
	}

	resp, err := h.service.GetMe(r.Context(), userID)
	if err != nil {
		httputil.WriteError(w, r, err)
		return
	}

	httputil.JSON(w, r, http.StatusOK, resp)
}

func (h *Handler) ListUsers(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	search := query.Get("search")

	var rolID int64
	if rID := query.Get("rol_id"); rID != "" {
		if parsed, err := strconv.ParseInt(rID, 10, 64); err == nil {
			rolID = parsed
		}
	}

	var activo *bool
	if act := query.Get("activo"); act != "" {
		if parsed, err := strconv.ParseBool(act); err == nil {
			activo = &parsed
		}
	}

	limit := int32(20)
	if l := query.Get("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil && parsed > 0 {
			limit = int32(parsed)
		}
	}

	offset := int32(0)
	if o := query.Get("offset"); o != "" {
		if parsed, err := strconv.Atoi(o); err == nil && parsed >= 0 {
			offset = int32(parsed)
		}
	}

	resp, err := h.service.ListUsers(r.Context(), search, rolID, activo, limit, offset)
	if err != nil {
		httputil.WriteError(w, r, err)
		return
	}

	httputil.JSON(w, r, http.StatusOK, resp)
}

func (h *Handler) CreateUser(w http.ResponseWriter, r *http.Request) {
	authorID, ok := middleware.GetUserID(r.Context())
	if !ok {
		httputil.WriteError(w, r, httputil.Unauthorized("No autenticado"))
		return
	}
	authorRol, _ := middleware.GetRolCodigoFromContext(r.Context())

	var req CreateUserRequest
	if err := httputil.DecodeJSON(r, &req); err != nil {
		httputil.WriteError(w, r, err)
		return
	}

	if err := httputil.ValidateStruct(&req); err != nil {
		httputil.WriteError(w, r, httputil.BadRequest("Validación fallida", err))
		return
	}

	resp, err := h.service.CreateUser(r.Context(), authorID, authorRol, req)
	if err != nil {
		httputil.WriteError(w, r, err)
		return
	}

	httputil.JSON(w, r, http.StatusCreated, resp)
}

func (h *Handler) UpdateUser(w http.ResponseWriter, r *http.Request) {
	authorID, ok := middleware.GetUserID(r.Context())
	if !ok {
		httputil.WriteError(w, r, httputil.Unauthorized("No autenticado"))
		return
	}
	authorRol, _ := middleware.GetRolCodigoFromContext(r.Context())

	idStr := chi.URLParam(r, "id")
	targetID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		httputil.WriteError(w, r, httputil.BadRequest("ID de usuario inválido"))
		return
	}

	var req UpdateUserRequest
	if err := httputil.DecodeJSON(r, &req); err != nil {
		httputil.WriteError(w, r, err)
		return
	}

	if err := httputil.ValidateStruct(&req); err != nil {
		httputil.WriteError(w, r, httputil.BadRequest("Validación fallida", err))
		return
	}

	if err := h.service.UpdateUser(r.Context(), authorID, authorRol, targetID, req); err != nil {
		httputil.WriteError(w, r, err)
		return
	}

	httputil.JSON(w, r, http.StatusOK, map[string]string{"message": "Usuario actualizado exitosamente"})
}

func (h *Handler) ListRoles(w http.ResponseWriter, r *http.Request) {
	roles, err := h.service.ListRoles(r.Context())
	if err != nil {
		httputil.WriteError(w, r, err)
		return
	}

	httputil.JSON(w, r, http.StatusOK, roles)
}

func (h *Handler) UpdateRolePermissions(w http.ResponseWriter, r *http.Request) {
	authorID, ok := middleware.GetUserID(r.Context())
	if !ok {
		httputil.WriteError(w, r, httputil.Unauthorized("No autenticado"))
		return
	}
	authorRol, _ := middleware.GetRolCodigoFromContext(r.Context())

	idStr := chi.URLParam(r, "id")
	rolID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		httputil.WriteError(w, r, httputil.BadRequest("ID de rol inválido"))
		return
	}

	var req UpdateRolePermissionsRequest
	if err := httputil.DecodeJSON(r, &req); err != nil {
		httputil.WriteError(w, r, err)
		return
	}

	if err := httputil.ValidateStruct(&req); err != nil {
		httputil.WriteError(w, r, httputil.BadRequest("Validación fallida", err))
		return
	}

	if err := h.service.UpdateRolePermissions(r.Context(), authorID, authorRol, rolID, req); err != nil {
		httputil.WriteError(w, r, err)
		return
	}

	httputil.JSON(w, r, http.StatusOK, map[string]string{"message": "Permisos de rol actualizados exitosamente"})
}

func (h *Handler) ListAuditLogs(w http.ResponseWriter, r *http.Request) {
	authorRol, _ := middleware.GetRolCodigoFromContext(r.Context())

	query := r.URL.Query()
	tabla := query.Get("tabla")

	var usuarioID int64
	if uID := query.Get("usuario_id"); uID != "" {
		if parsed, err := strconv.ParseInt(uID, 10, 64); err == nil {
			usuarioID = parsed
		}
	}

	var fechaInicio, fechaFin *time.Time
	if fi := query.Get("fecha_inicio"); fi != "" {
		if parsed, err := time.Parse(time.RFC3339, fi); err == nil {
			fechaInicio = &parsed
		}
	}
	if ff := query.Get("fecha_fin"); ff != "" {
		if parsed, err := time.Parse(time.RFC3339, ff); err == nil {
			fechaFin = &parsed
		}
	}

	limit := int32(20)
	if l := query.Get("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil && parsed > 0 {
			limit = int32(parsed)
		}
	}

	offset := int32(0)
	if o := query.Get("offset"); o != "" {
		if parsed, err := strconv.Atoi(o); err == nil && parsed >= 0 {
			offset = int32(parsed)
		}
	}

	resp, err := h.service.ListAuditLogs(r.Context(), authorRol, tabla, usuarioID, fechaInicio, fechaFin, limit, offset)
	if err != nil {
		httputil.WriteError(w, r, err)
		return
	}

	httputil.JSON(w, r, http.StatusOK, resp)
}
