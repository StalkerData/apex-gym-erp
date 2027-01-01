package inventario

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

func (h *Handler) ListCategoriasActivos(w http.ResponseWriter, r *http.Request) {
	soloActivas := r.URL.Query().Get("solo_activas") == "true"
	cats, err := h.service.ListCategoriasActivos(r.Context(), soloActivas)
	if err != nil {
		httputil.WriteError(w, r, err)
		return
	}
	httputil.JSON(w, r, http.StatusOK, cats)
}

func (h *Handler) CreateCategoriaActivo(w http.ResponseWriter, r *http.Request) {
	authorID, _ := middleware.GetUserID(r.Context())
	authorRol, _ := middleware.GetRolCodigoFromContext(r.Context())

	var req CreateCategoriaActivoRequest
	if err := httputil.DecodeJSON(r, &req); err != nil {
		httputil.WriteError(w, r, err)
		return
	}
	if err := httputil.ValidateStruct(&req); err != nil {
		httputil.WriteError(w, r, httputil.BadRequest("Validación fallida", err))
		return
	}

	cat, err := h.service.CreateCategoriaActivo(r.Context(), authorID, authorRol, req)
	if err != nil {
		httputil.WriteError(w, r, err)
		return
	}
	httputil.JSON(w, r, http.StatusCreated, cat)
}

func (h *Handler) ListUbicaciones(w http.ResponseWriter, r *http.Request) {
	soloActivas := r.URL.Query().Get("solo_activas") == "true"
	ubis, err := h.service.ListUbicacionesGym(r.Context(), soloActivas)
	if err != nil {
		httputil.WriteError(w, r, err)
		return
	}
	httputil.JSON(w, r, http.StatusOK, ubis)
}

func (h *Handler) CreateUbicacion(w http.ResponseWriter, r *http.Request) {
	authorID, _ := middleware.GetUserID(r.Context())
	authorRol, _ := middleware.GetRolCodigoFromContext(r.Context())

	var req CreateUbicacionGymRequest
	if err := httputil.DecodeJSON(r, &req); err != nil {
		httputil.WriteError(w, r, err)
		return
	}
	if err := httputil.ValidateStruct(&req); err != nil {
		httputil.WriteError(w, r, httputil.BadRequest("Validación fallida", err))
		return
	}

	ubi, err := h.service.CreateUbicacionGym(r.Context(), authorID, authorRol, req)
	if err != nil {
		httputil.WriteError(w, r, err)
		return
	}
	httputil.JSON(w, r, http.StatusCreated, ubi)
}

func (h *Handler) ListActivos(w http.ResponseWriter, r *http.Request) {
	var catID, ubiID *int64
	if cStr := r.URL.Query().Get("categoria_id"); cStr != "" {
		if c, err := strconv.ParseInt(cStr, 10, 64); err == nil {
			catID = &c
		}
	}
	if uStr := r.URL.Query().Get("ubicacion_id"); uStr != "" {
		if u, err := strconv.ParseInt(uStr, 10, 64); err == nil {
			ubiID = &u
		}
	}

	activos, err := h.service.ListActivos(r.Context(), catID, ubiID)
	if err != nil {
		httputil.WriteError(w, r, err)
		return
	}
	httputil.JSON(w, r, http.StatusOK, activos)
}

func (h *Handler) GetActivoByID(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		httputil.WriteError(w, r, httputil.BadRequest("ID de activo inválido"))
		return
	}

	activo, err := h.service.GetActivoByID(r.Context(), id)
	if err != nil {
		httputil.WriteError(w, r, err)
		return
	}
	httputil.JSON(w, r, http.StatusOK, activo)
}

func (h *Handler) CreateActivo(w http.ResponseWriter, r *http.Request) {
	authorID, _ := middleware.GetUserID(r.Context())
	authorRol, _ := middleware.GetRolCodigoFromContext(r.Context())

	var req CreateActivoRequest
	if err := httputil.DecodeJSON(r, &req); err != nil {
		httputil.WriteError(w, r, err)
		return
	}
	if err := httputil.ValidateStruct(&req); err != nil {
		httputil.WriteError(w, r, httputil.BadRequest("Validación fallida", err))
		return
	}

	activo, err := h.service.CreateActivo(r.Context(), authorID, authorRol, req)
	if err != nil {
		httputil.WriteError(w, r, err)
		return
	}
	httputil.JSON(w, r, http.StatusCreated, activo)
}

func (h *Handler) UpdateActivo(w http.ResponseWriter, r *http.Request) {
	authorID, _ := middleware.GetUserID(r.Context())
	authorRol, _ := middleware.GetRolCodigoFromContext(r.Context())

	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		httputil.WriteError(w, r, httputil.BadRequest("ID de activo inválido"))
		return
	}

	var req UpdateActivoRequest
	if err := httputil.DecodeJSON(r, &req); err != nil {
		httputil.WriteError(w, r, err)
		return
	}
	if err := httputil.ValidateStruct(&req); err != nil {
		httputil.WriteError(w, r, httputil.BadRequest("Validación fallida", err))
		return
	}

	if err := h.service.UpdateActivo(r.Context(), authorID, authorRol, id, req); err != nil {
		httputil.WriteError(w, r, err)
		return
	}
	httputil.JSON(w, r, http.StatusOK, map[string]string{"message": "Activo actualizado exitosamente"})
}

func (h *Handler) ListActivosNovedades(w http.ResponseWriter, r *http.Request) {
	authorRol, _ := middleware.GetRolCodigoFromContext(r.Context())

	idStr := chi.URLParam(r, "id")
	activoID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		httputil.WriteError(w, r, httputil.BadRequest("ID de activo inválido"))
		return
	}

	limite := int32(20)
	if lStr := r.URL.Query().Get("limite"); lStr != "" {
		if l, err := strconv.Atoi(lStr); err == nil && l > 0 {
			limite = int32(l)
		}
	}
	desplazamiento := int32(0)
	if dStr := r.URL.Query().Get("desplazamiento"); dStr != "" {
		if d, err := strconv.Atoi(dStr); err == nil && d >= 0 {
			desplazamiento = int32(d)
		}
	}

	novs, err := h.service.ListActivosNovedades(r.Context(), authorRol, activoID, limite, desplazamiento)
	if err != nil {
		httputil.WriteError(w, r, err)
		return
	}
	httputil.JSON(w, r, http.StatusOK, novs)
}

func (h *Handler) CreateActivoNovedad(w http.ResponseWriter, r *http.Request) {
	authorID, _ := middleware.GetUserID(r.Context())
	authorRol, _ := middleware.GetRolCodigoFromContext(r.Context())

	idStr := chi.URLParam(r, "id")
	activoID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		httputil.WriteError(w, r, httputil.BadRequest("ID de activo inválido"))
		return
	}

	var req CreateActivoNovedadRequest
	if err := httputil.DecodeJSON(r, &req); err != nil {
		httputil.WriteError(w, r, err)
		return
	}
	if err := httputil.ValidateStruct(&req); err != nil {
		httputil.WriteError(w, r, httputil.BadRequest("Validación fallida", err))
		return
	}

	nov, err := h.service.CreateActivoNovedad(r.Context(), authorID, authorRol, activoID, req)
	if err != nil {
		httputil.WriteError(w, r, err)
		return
	}
	httputil.JSON(w, r, http.StatusCreated, nov)
}

// --- TIENDA / PRODUCTOS & MOVIMIENTOS ---

func (h *Handler) ListCategoriasProductos(w http.ResponseWriter, r *http.Request) {
	soloActivas := r.URL.Query().Get("solo_activas") == "true"
	cats, err := h.service.ListCategoriasProductos(r.Context(), soloActivas)
	if err != nil {
		httputil.WriteError(w, r, err)
		return
	}
	httputil.JSON(w, r, http.StatusOK, cats)
}

func (h *Handler) CreateCategoriaProducto(w http.ResponseWriter, r *http.Request) {
	authorID, _ := middleware.GetUserID(r.Context())
	authorRol, _ := middleware.GetRolCodigoFromContext(r.Context())

	var req CreateCategoriaProductoRequest
	if err := httputil.DecodeJSON(r, &req); err != nil {
		httputil.WriteError(w, r, err)
		return
	}
	if err := httputil.ValidateStruct(&req); err != nil {
		httputil.WriteError(w, r, httputil.BadRequest("Validación fallida", err))
		return
	}

	cp, err := h.service.CreateCategoriaProducto(r.Context(), authorID, authorRol, req)
	if err != nil {
		httputil.WriteError(w, r, err)
		return
	}
	httputil.JSON(w, r, http.StatusCreated, cp)
}

func (h *Handler) ListProductos(w http.ResponseWriter, r *http.Request) {
	var catID *int64
	if cStr := r.URL.Query().Get("categoria_id"); cStr != "" {
		if c, err := strconv.ParseInt(cStr, 10, 64); err == nil {
			catID = &c
		}
	}
	var soloCritico *bool
	if sStr := r.URL.Query().Get("solo_stock_critico"); sStr == "true" {
		b := true
		soloCritico = &b
	}
	var busqueda *string
	if bStr := r.URL.Query().Get("busqueda"); bStr != "" {
		busqueda = &bStr
	}

	limite := int32(50)
	if lStr := r.URL.Query().Get("limite"); lStr != "" {
		if l, err := strconv.Atoi(lStr); err == nil && l > 0 {
			limite = int32(l)
		}
	}
	desplazamiento := int32(0)
	if dStr := r.URL.Query().Get("desplazamiento"); dStr != "" {
		if d, err := strconv.Atoi(dStr); err == nil && d >= 0 {
			desplazamiento = int32(d)
		}
	}

	prods, err := h.service.ListProductos(r.Context(), catID, soloCritico, busqueda, limite, desplazamiento)
	if err != nil {
		httputil.WriteError(w, r, err)
		return
	}
	httputil.JSON(w, r, http.StatusOK, prods)
}

func (h *Handler) GetProductoByID(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		httputil.WriteError(w, r, httputil.BadRequest("ID de producto inválido"))
		return
	}

	prod, err := h.service.GetProductoByID(r.Context(), id)
	if err != nil {
		httputil.WriteError(w, r, err)
		return
	}
	httputil.JSON(w, r, http.StatusOK, prod)
}

func (h *Handler) CreateProducto(w http.ResponseWriter, r *http.Request) {
	authorID, _ := middleware.GetUserID(r.Context())
	authorRol, _ := middleware.GetRolCodigoFromContext(r.Context())

	var req CreateProductoRequest
	if err := httputil.DecodeJSON(r, &req); err != nil {
		httputil.WriteError(w, r, err)
		return
	}
	if err := httputil.ValidateStruct(&req); err != nil {
		httputil.WriteError(w, r, httputil.BadRequest("Validación fallida", err))
		return
	}

	prod, err := h.service.CreateProducto(r.Context(), authorID, authorRol, req)
	if err != nil {
		httputil.WriteError(w, r, err)
		return
	}
	httputil.JSON(w, r, http.StatusCreated, prod)
}

func (h *Handler) UpdateProducto(w http.ResponseWriter, r *http.Request) {
	authorID, _ := middleware.GetUserID(r.Context())
	authorRol, _ := middleware.GetRolCodigoFromContext(r.Context())

	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		httputil.WriteError(w, r, httputil.BadRequest("ID de producto inválido"))
		return
	}

	var req UpdateProductoRequest
	if err := httputil.DecodeJSON(r, &req); err != nil {
		httputil.WriteError(w, r, err)
		return
	}
	if err := httputil.ValidateStruct(&req); err != nil {
		httputil.WriteError(w, r, httputil.BadRequest("Validación fallida", err))
		return
	}

	if err := h.service.UpdateProducto(r.Context(), authorID, authorRol, id, req); err != nil {
		httputil.WriteError(w, r, err)
		return
	}
	httputil.JSON(w, r, http.StatusOK, map[string]string{"message": "Producto actualizado exitosamente"})
}

func (h *Handler) ListInventarioMovimientos(w http.ResponseWriter, r *http.Request) {
	authorRol, _ := middleware.GetRolCodigoFromContext(r.Context())

	idStr := chi.URLParam(r, "id")
	productoID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		httputil.WriteError(w, r, httputil.BadRequest("ID de producto inválido"))
		return
	}

	limite := int32(20)
	if lStr := r.URL.Query().Get("limite"); lStr != "" {
		if l, err := strconv.Atoi(lStr); err == nil && l > 0 {
			limite = int32(l)
		}
	}
	desplazamiento := int32(0)
	if dStr := r.URL.Query().Get("desplazamiento"); dStr != "" {
		if d, err := strconv.Atoi(dStr); err == nil && d >= 0 {
			desplazamiento = int32(d)
		}
	}

	movs, err := h.service.ListInventarioMovimientos(r.Context(), authorRol, productoID, limite, desplazamiento)
	if err != nil {
		httputil.WriteError(w, r, err)
		return
	}
	httputil.JSON(w, r, http.StatusOK, movs)
}

func (h *Handler) CreateInventarioMovimiento(w http.ResponseWriter, r *http.Request) {
	authorID, _ := middleware.GetUserID(r.Context())
	authorRol, _ := middleware.GetRolCodigoFromContext(r.Context())

	idStr := chi.URLParam(r, "id")
	productoID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		httputil.WriteError(w, r, httputil.BadRequest("ID de producto inválido"))
		return
	}

	var req CreateInventarioMovimientoRequest
	if err := httputil.DecodeJSON(r, &req); err != nil {
		httputil.WriteError(w, r, err)
		return
	}
	if err := httputil.ValidateStruct(&req); err != nil {
		httputil.WriteError(w, r, httputil.BadRequest("Validación fallida", err))
		return
	}

	mov, err := h.service.CreateInventarioMovimiento(r.Context(), authorID, authorRol, productoID, req)
	if err != nil {
		httputil.WriteError(w, r, err)
		return
	}
	httputil.JSON(w, r, http.StatusCreated, mov)
}
