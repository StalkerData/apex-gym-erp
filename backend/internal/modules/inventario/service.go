package inventario

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/apex-gym-erp/backend/internal/platform/database"
	"github.com/apex-gym-erp/backend/internal/platform/database/sqlc"
	"github.com/apex-gym-erp/backend/internal/platform/httputil"
)

type Service struct {
	db   *sqlc.Queries
	pool *pgxpool.Pool
}

func NewService(db *sqlc.Queries, pool *pgxpool.Pool) *Service {
	return &Service{db: db, pool: pool}
}

func (s *Service) ListCategoriasActivos(ctx context.Context, soloActivas bool) ([]sqlc.CategoriasActivo, error) {
	var nActivo pgtype.Bool
	if soloActivas {
		nActivo = pgtype.Bool{Bool: true, Valid: true}
	}
	return s.db.ListCategoriasActivos(ctx, nActivo)
}

func (s *Service) CreateCategoriaActivo(ctx context.Context, authorID int64, authorRol string, req CreateCategoriaActivoRequest) (sqlc.CategoriasActivo, error) {
	if authorRol != "ADMIN" {
		return sqlc.CategoriasActivo{}, httputil.Forbidden("Solo el Administrador puede crear categorías de activos")
	}

	activo := true
	if req.Activo != nil {
		activo = *req.Activo
	}

	var created sqlc.CategoriasActivo
	err := database.WithTxAndAudit(ctx, s.pool, authorID, func(tx pgx.Tx) error {
		qtx := s.db.WithTx(tx)
		c, txErr := qtx.CreateCategoriaActivo(ctx, sqlc.CreateCategoriaActivoParams{
			Nombre: req.Nombre,
			Activo: activo,
		})
		if txErr != nil {
			return httputil.Conflict("Ya existe una categoría de activos con ese nombre o datos inválidos")
		}
		created = c
		return nil
	})

	return created, err
}

func (s *Service) ListUbicacionesGym(ctx context.Context, soloActivas bool) ([]sqlc.UbicacionesGym, error) {
	var nActivo pgtype.Bool
	if soloActivas {
		nActivo = pgtype.Bool{Bool: true, Valid: true}
	}
	return s.db.ListUbicacionesGym(ctx, nActivo)
}

func (s *Service) CreateUbicacionGym(ctx context.Context, authorID int64, authorRol string, req CreateUbicacionGymRequest) (sqlc.UbicacionesGym, error) {
	if authorRol != "ADMIN" {
		return sqlc.UbicacionesGym{}, httputil.Forbidden("Solo el Administrador puede crear ubicaciones físicas")
	}

	var desc pgtype.Text
	if req.Descripcion != nil {
		desc = pgtype.Text{String: *req.Descripcion, Valid: true}
	}
	activo := true
	if req.Activo != nil {
		activo = *req.Activo
	}

	var created sqlc.UbicacionesGym
	err := database.WithTxAndAudit(ctx, s.pool, authorID, func(tx pgx.Tx) error {
		qtx := s.db.WithTx(tx)
		u, txErr := qtx.CreateUbicacionGym(ctx, sqlc.CreateUbicacionGymParams{
			Nombre:      req.Nombre,
			Descripcion: desc,
			Activo:      activo,
		})
		if txErr != nil {
			return httputil.Conflict("Ya existe una ubicación con ese nombre o datos inválidos")
		}
		created = u
		return nil
	})

	return created, err
}

func (s *Service) ListActivos(ctx context.Context, categoriaID, ubicacionID *int64) ([]sqlc.ListActivosEquiposRow, error) {
	var catArg, ubiArg pgtype.Int8
	if categoriaID != nil {
		catArg = pgtype.Int8{Int64: *categoriaID, Valid: true}
	}
	if ubicacionID != nil {
		ubiArg = pgtype.Int8{Int64: *ubicacionID, Valid: true}
	}
	return s.db.ListActivosEquipos(ctx, sqlc.ListActivosEquiposParams{
		CategoriaActivoID: catArg,
		UbicacionID:       ubiArg,
	})
}

func (s *Service) GetActivoByID(ctx context.Context, id int64) (sqlc.GetActivoByIDRow, error) {
	activo, err := s.db.GetActivoByID(ctx, id)
	if err != nil {
		return sqlc.GetActivoByIDRow{}, httputil.NotFound("Activo no encontrado")
	}
	return activo, nil
}

func (s *Service) CreateActivo(ctx context.Context, authorID int64, authorRol string, req CreateActivoRequest) (sqlc.ActivosEquipo, error) {
	if authorRol != "ADMIN" {
		return sqlc.ActivosEquipo{}, httputil.Forbidden("Solo el Administrador puede registrar nuevos activos")
	}

	var codigo pgtype.Text
	if req.CodigoInterno != nil && *req.CodigoInterno != "" {
		codigo = pgtype.Text{String: *req.CodigoInterno, Valid: true}
	}
	var desc pgtype.Text
	if req.Descripcion != nil {
		desc = pgtype.Text{String: *req.Descripcion, Valid: true}
	}

	var created sqlc.ActivosEquipo
	err := database.WithTxAndAudit(ctx, s.pool, authorID, func(tx pgx.Tx) error {
		qtx := s.db.WithTx(tx)
		a, txErr := qtx.CreateActivoEquipo(ctx, sqlc.CreateActivoEquipoParams{
			CategoriaActivoID: req.CategoriaActivoID,
			UbicacionID:       req.UbicacionID,
			CodigoInterno:     codigo,
			Nombre:            req.Nombre,
			Descripcion:       desc,
			Cantidad:          int32(req.Cantidad),
		})
		if txErr != nil {
			return httputil.Conflict("Error al registrar activo (código interno duplicado o referencias inválidas)")
		}
		created = a
		return nil
	})

	return created, err
}

func (s *Service) UpdateActivo(ctx context.Context, authorID int64, authorRol string, id int64, req UpdateActivoRequest) error {
	if authorRol != "ADMIN" {
		return httputil.Forbidden("Solo el Administrador puede actualizar activos")
	}

	var codigo pgtype.Text
	if req.CodigoInterno != nil && *req.CodigoInterno != "" {
		codigo = pgtype.Text{String: *req.CodigoInterno, Valid: true}
	}
	var desc pgtype.Text
	if req.Descripcion != nil {
		desc = pgtype.Text{String: *req.Descripcion, Valid: true}
	}

	return database.WithTxAndAudit(ctx, s.pool, authorID, func(tx pgx.Tx) error {
		qtx := s.db.WithTx(tx)
		_, err := qtx.GetActivoByID(ctx, id)
		if err != nil {
			return httputil.NotFound("Activo no encontrado")
		}

		return qtx.UpdateActivoEquipo(ctx, sqlc.UpdateActivoEquipoParams{
			ID:                id,
			CategoriaActivoID: req.CategoriaActivoID,
			UbicacionID:       req.UbicacionID,
			CodigoInterno:     codigo,
			Nombre:            req.Nombre,
			Descripcion:       desc,
		})
	})
}

func (s *Service) CreateActivoNovedad(ctx context.Context, authorID int64, authorRol string, activoID int64, req CreateActivoNovedadRequest) (sqlc.ActivosNovedade, error) {
	if authorRol != "ADMIN" && authorRol != "RECEPCION" {
		return sqlc.ActivosNovedade{}, httputil.Forbidden("Solo personal ADMIN o RECEPCION puede reportar novedades de activos")
	}

	var created sqlc.ActivosNovedade
	err := database.WithTxAndAudit(ctx, s.pool, authorID, func(tx pgx.Tx) error {
		qtx := s.db.WithTx(tx)
		activo, err := qtx.GetActivoByID(ctx, activoID)
		if err != nil {
			return httputil.NotFound("Activo no encontrado")
		}

		cantidadAnterior := int(activo.Cantidad)
		var cantidadNueva int
		afectada := req.CantidadAfectada

		switch req.TipoNovedad {
		case "INGRESO_COMPRA":
			cantidadNueva = cantidadAnterior + afectada
		case "SALIDA_DANO", "SALIDA_PERDIDA", "BAJA", "MANTENIMIENTO":
			cantidadNueva = cantidadAnterior - afectada
			if cantidadNueva < 0 {
				return httputil.BadRequest("La cantidad a restar supera el stock disponible del activo")
			}
		case "INVENTARIO_GENERAL":
			cantidadNueva = afectada
			if cantidadNueva < 0 {
				return httputil.BadRequest("La cantidad no puede ser negativa")
			}
			afectada = intAbs(cantidadNueva - cantidadAnterior)
		default:
			return httputil.BadRequest("Tipo de novedad inválido")
		}

		if err := qtx.UpdateActivoCantidad(ctx, sqlc.UpdateActivoCantidadParams{
			ID:       activoID,
			Cantidad: int32(cantidadNueva),
		}); err != nil {
			return httputil.Internal(err)
		}

		nov, err := qtx.CreateActivoNovedad(ctx, sqlc.CreateActivoNovedadParams{
			ActivoID:         activoID,
			UbicacionID:      activo.UbicacionID,
			UsuarioID:        authorID,
			TipoNovedad:      req.TipoNovedad,
			CantidadAfectada: int32(afectada),
			CantidadAnterior: int32(cantidadAnterior),
			CantidadNueva:    int32(cantidadNueva),
			Observacion:      req.Observacion,
		})
		if err != nil {
			return httputil.Internal(err)
		}

		created = nov
		return nil
	})

	return created, err
}

func (s *Service) ListActivosNovedades(ctx context.Context, authorRol string, activoID int64, limite, desplazamiento int32) ([]sqlc.ListActivosNovedadesByActivoRow, error) {
	if authorRol != "ADMIN" && authorRol != "RECEPCION" {
		return nil, httputil.Forbidden("Solo personal ADMIN o RECEPCION puede ver el historial de novedades")
	}
	if limite <= 0 {
		limite = 20
	}
	return s.db.ListActivosNovedadesByActivo(ctx, sqlc.ListActivosNovedadesByActivoParams{
		ActivoID:       activoID,
		Limite:         limite,
		Desplazamiento: desplazamiento,
	})
}

// --- TIENDA / PRODUCTOS & MOVIMIENTOS ---

func (s *Service) ListCategoriasProductos(ctx context.Context, soloActivas bool) ([]sqlc.CategoriasProducto, error) {
	var nActivo pgtype.Bool
	if soloActivas {
		nActivo = pgtype.Bool{Bool: true, Valid: true}
	}
	return s.db.ListCategoriasProductos(ctx, nActivo)
}

func (s *Service) CreateCategoriaProducto(ctx context.Context, authorID int64, authorRol string, req CreateCategoriaProductoRequest) (sqlc.CategoriasProducto, error) {
	if authorRol != "ADMIN" {
		return sqlc.CategoriasProducto{}, httputil.Forbidden("Solo el Administrador puede crear categorías de productos")
	}

	activo := true
	if req.Activo != nil {
		activo = *req.Activo
	}

	var created sqlc.CategoriasProducto
	err := database.WithTxAndAudit(ctx, s.pool, authorID, func(tx pgx.Tx) error {
		qtx := s.db.WithTx(tx)
		cp, txErr := qtx.CreateCategoriaProducto(ctx, sqlc.CreateCategoriaProductoParams{
			Nombre: req.Nombre,
			Activo: activo,
		})
		if txErr != nil {
			return httputil.Conflict("Ya existe una categoría de productos con ese nombre o datos inválidos")
		}
		created = cp
		return nil
	})

	return created, err
}

func (s *Service) ListProductos(ctx context.Context, categoriaID *int64, soloStockCritico *bool, busqueda *string, limite, desplazamiento int32) ([]sqlc.ListProductosRow, error) {
	if limite <= 0 {
		limite = 50
	}
	var catArg pgtype.Int8
	if categoriaID != nil {
		catArg = pgtype.Int8{Int64: *categoriaID, Valid: true}
	}
	var critArg pgtype.Bool
	if soloStockCritico != nil {
		critArg = pgtype.Bool{Bool: *soloStockCritico, Valid: true}
	}
	var textArg pgtype.Text
	if busqueda != nil && *busqueda != "" {
		textArg = pgtype.Text{String: *busqueda, Valid: true}
	}

	return s.db.ListProductos(ctx, sqlc.ListProductosParams{
		CategoriaID:      catArg,
		Activo:           pgtype.Bool{Bool: true, Valid: true}, // por defecto listar activos
		SoloStockCritico: critArg,
		Busqueda:         textArg,
		Limite:           limite,
		Desplazamiento:   desplazamiento,
	})
}

func (s *Service) GetProductoByID(ctx context.Context, id int64) (sqlc.GetProductoByIDRow, error) {
	prod, err := s.db.GetProductoByID(ctx, id)
	if err != nil {
		return sqlc.GetProductoByIDRow{}, httputil.NotFound("Producto no encontrado")
	}
	return prod, nil
}

func (s *Service) CreateProducto(ctx context.Context, authorID int64, authorRol string, req CreateProductoRequest) (sqlc.Producto, error) {
	if authorRol != "ADMIN" {
		return sqlc.Producto{}, httputil.Forbidden("Solo el Administrador puede registrar nuevos productos")
	}

	var sku pgtype.Text
	if req.SKU != nil && *req.SKU != "" {
		sku = pgtype.Text{String: *req.SKU, Valid: true}
	}
	var desc pgtype.Text
	if req.Descripcion != nil {
		desc = pgtype.Text{String: *req.Descripcion, Valid: true}
	}
	activo := true
	if req.Activo != nil {
		activo = *req.Activo
	}

	var created sqlc.Producto
	err := database.WithTxAndAudit(ctx, s.pool, authorID, func(tx pgx.Tx) error {
		qtx := s.db.WithTx(tx)
		p, txErr := qtx.CreateProducto(ctx, sqlc.CreateProductoParams{
			CategoriaID: req.CategoriaID,
			Sku:         sku,
			Nombre:      req.Nombre,
			Descripcion: desc,
			CostoCompra: req.CostoCompra,
			PrecioVenta: req.PrecioVenta,
			StockActual: int32(req.StockActual),
			StockMinimo: int32(req.StockMinimo),
			Activo:      activo,
		})
		if txErr != nil {
			return httputil.Conflict("Error al registrar producto (SKU o nombre duplicados, o categoría inválida)")
		}
		created = p
		return nil
	})

	return created, err
}

func (s *Service) UpdateProducto(ctx context.Context, authorID int64, authorRol string, id int64, req UpdateProductoRequest) error {
	if authorRol != "ADMIN" {
		return httputil.Forbidden("Solo el Administrador puede actualizar productos")
	}

	var sku pgtype.Text
	if req.SKU != nil && *req.SKU != "" {
		sku = pgtype.Text{String: *req.SKU, Valid: true}
	}
	var desc pgtype.Text
	if req.Descripcion != nil {
		desc = pgtype.Text{String: *req.Descripcion, Valid: true}
	}
	activo := true
	if req.Activo != nil {
		activo = *req.Activo
	}

	return database.WithTxAndAudit(ctx, s.pool, authorID, func(tx pgx.Tx) error {
		qtx := s.db.WithTx(tx)
		_, err := qtx.GetProductoByID(ctx, id)
		if err != nil {
			return httputil.NotFound("Producto no encontrado")
		}

		return qtx.UpdateProducto(ctx, sqlc.UpdateProductoParams{
			ID:          id,
			CategoriaID: req.CategoriaID,
			Sku:         sku,
			Nombre:      req.Nombre,
			Descripcion: desc,
			CostoCompra: req.CostoCompra,
			PrecioVenta: req.PrecioVenta,
			StockMinimo: int32(req.StockMinimo),
			Activo:      activo,
		})
	})
}

func (s *Service) CreateInventarioMovimiento(ctx context.Context, authorID int64, authorRol string, productoID int64, req CreateInventarioMovimientoRequest) (sqlc.InventarioMovimiento, error) {
	if authorRol != "ADMIN" && authorRol != "RECEPCION" {
		return sqlc.InventarioMovimiento{}, httputil.Forbidden("Solo personal ADMIN o RECEPCION puede registrar movimientos de inventario")
	}

	var created sqlc.InventarioMovimiento
	err := database.WithTxAndAudit(ctx, s.pool, authorID, func(tx pgx.Tx) error {
		qtx := s.db.WithTx(tx)
		prod, err := qtx.GetProductoByID(ctx, productoID)
		if err != nil {
			return httputil.NotFound("Producto no encontrado")
		}

		stockAnterior := int(prod.StockActual)
		var stockNuevo int

		switch req.TipoMovimiento {
		case "ENTRADA_COMPRA", "REVERSO":
			stockNuevo = stockAnterior + req.Cantidad
		case "SALIDA_DANO", "SALIDA_PERDIDA_ROBO", "VENCIMIENTO", "AJUSTE":
			stockNuevo = stockAnterior - req.Cantidad
			if stockNuevo < 0 {
				return httputil.BadRequest("La cantidad a retirar supera el stock actual disponible del producto")
			}
		default:
			return httputil.BadRequest("Tipo de movimiento de inventario inválido")
		}

		if err := qtx.UpdateProductoStock(ctx, sqlc.UpdateProductoStockParams{
			ID:          productoID,
			StockActual: int32(stockNuevo),
		}); err != nil {
			return httputil.Internal(err)
		}

		var obs pgtype.Text
		if req.Observacion != nil {
			obs = pgtype.Text{String: *req.Observacion, Valid: true}
		}

		mov, err := qtx.CreateInventarioMovimiento(ctx, sqlc.CreateInventarioMovimientoParams{
			ProductoID:     productoID,
			PagoID:         pgtype.Int8{Valid: false},
			UsuarioID:      authorID,
			TipoMovimiento: req.TipoMovimiento,
			Cantidad:       int32(req.Cantidad),
			StockAnterior:  int32(stockAnterior),
			StockNuevo:     int32(stockNuevo),
			Observacion:    obs,
		})
		if err != nil {
			return httputil.Internal(err)
		}

		created = mov
		return nil
	})

	return created, err
}

func (s *Service) ListInventarioMovimientos(ctx context.Context, authorRol string, productoID int64, limite, desplazamiento int32) ([]sqlc.ListInventarioMovimientosByProductoRow, error) {
	if authorRol != "ADMIN" && authorRol != "RECEPCION" {
		return nil, httputil.Forbidden("Solo personal ADMIN o RECEPCION puede ver el historial de movimientos")
	}
	if limite <= 0 {
		limite = 20
	}
	return s.db.ListInventarioMovimientosByProducto(ctx, sqlc.ListInventarioMovimientosByProductoParams{
		ProductoID:     productoID,
		Limite:         limite,
		Desplazamiento: desplazamiento,
	})
}

func intAbs(a int) int {
	if a < 0 {
		return -a
	}
	return a
}
