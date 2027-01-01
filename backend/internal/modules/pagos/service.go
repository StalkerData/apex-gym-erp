package pagos

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/apex-gym-erp/backend/internal/platform/database"
	"github.com/apex-gym-erp/backend/internal/platform/database/sqlc"
	"github.com/apex-gym-erp/backend/internal/platform/httputil"
	"github.com/apex-gym-erp/backend/internal/platform/pdf"
)

type Service struct {
	db   *sqlc.Queries
	pool *pgxpool.Pool
}

func NewService(db *sqlc.Queries, pool *pgxpool.Pool) *Service {
	return &Service{db: db, pool: pool}
}

func (s *Service) GetCajaActual(ctx context.Context, authorRol string) (sqlc.CajasTurno, error) {
	if authorRol != "ADMIN" && authorRol != "RECEPCION" {
		return sqlc.CajasTurno{}, httputil.Forbidden("Solo personal ADMIN o RECEPCION puede consultar el estado de caja")
	}

	caja, err := s.db.GetCajaAbierta(ctx)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return sqlc.CajasTurno{}, httputil.NotFound("No hay turno de caja abierto")
		}
		return sqlc.CajasTurno{}, httputil.Internal(err)
	}
	return caja, nil
}

func (s *Service) AbrirCaja(ctx context.Context, authorID int64, authorRol string, req AperturaCajaRequest) (sqlc.CajasTurno, error) {
	if authorRol != "ADMIN" && authorRol != "RECEPCION" {
		return sqlc.CajasTurno{}, httputil.Forbidden("Solo personal ADMIN o RECEPCION puede abrir turnos de caja")
	}

	if _, err := s.db.GetCajaAbierta(ctx); err == nil {
		return sqlc.CajasTurno{}, httputil.Conflict("Ya existe un turno de caja abierto actualmente")
	}

	var created sqlc.CajasTurno
	err := database.WithTxAndAudit(ctx, s.pool, authorID, func(tx pgx.Tx) error {
		qtx := s.db.WithTx(tx)
		c, txErr := qtx.CreateCajaApertura(ctx, sqlc.CreateCajaAperturaParams{
			UsuarioAperturaID:   authorID,
			BaseInicialEfectivo: req.BaseInicialEfectivo,
		})
		if txErr != nil {
			return httputil.Internal(txErr)
		}
		created = c
		return nil
	})

	return created, err
}

func (s *Service) GetArqueo(ctx context.Context, authorRol string, cajaID int64) (ArqueoResponse, error) {
	if authorRol != "ADMIN" && authorRol != "RECEPCION" {
		return ArqueoResponse{}, httputil.Forbidden("Solo personal ADMIN o RECEPCION puede consultar arqueos de caja")
	}

	arqueoRow, err := s.db.GetCajaArqueoByID(ctx, cajaID)
	if err != nil {
		return ArqueoResponse{}, httputil.NotFound("Turno de caja no encontrado")
	}

	transRows, err := s.db.ListTransferenciasCaja(ctx, pgtype.Int8{Int64: cajaID, Valid: true})
	if err != nil {
		return ArqueoResponse{}, httputil.Internal(err)
	}

	totalEfectivoEsperado := arqueoRow.BaseInicialEfectivo + arqueoRow.TotalEfectivoRecaudado

	transItems := make([]TransferenciaItem, len(transRows))
	for i, tr := range transRows {
		var ref *string
		if tr.ReferenciaTransaccion.Valid {
			ref = &tr.ReferenciaTransaccion.String
		}
		transItems[i] = TransferenciaItem{
			ID:                    tr.ID,
			MontoTotal:            tr.MontoTotal,
			ReferenciaTransaccion: ref,
			FechaPago:             tr.FechaPago.Format("2006-01-02 15:04:05"),
			MetodoPagoNombre:      tr.MetodoPagoNombre,
			CajeroEmail:           tr.CajeroEmail,
		}
	}

	var fechaCierreStr *string
	if arqueoRow.FechaCierre.Valid {
		sTime := arqueoRow.FechaCierre.Time.Format("2006-01-02 15:04:05")
		fechaCierreStr = &sTime
	}

	return ArqueoResponse{
		CajaTurnoID:                  arqueoRow.CajaTurnoID,
		FechaApertura:                arqueoRow.FechaApertura.Format("2006-01-02 15:04:05"),
		FechaCierre:                  fechaCierreStr,
		CajaEstado:                   arqueoRow.CajaEstado,
		BaseInicialEfectivo:          arqueoRow.BaseInicialEfectivo,
		TotalEfectivoRecaudado:       arqueoRow.TotalEfectivoRecaudado,
		TotalTransferenciasRecaudado: arqueoRow.TotalTransferenciasRecaudado,
		TotalRecaudadoTurno:          arqueoRow.TotalRecaudadoTurno,
		TotalEfectivoEsperado:        totalEfectivoEsperado,
		TransferenciasDetalle:        transItems,
	}, nil
}

func (s *Service) CerrarCaja(ctx context.Context, authorID int64, authorRol string, cajaID int64, req CierreCajaRequest) (sqlc.CajasTurno, error) {
	if authorRol != "ADMIN" && authorRol != "RECEPCION" {
		return sqlc.CajasTurno{}, httputil.Forbidden("Solo personal ADMIN o RECEPCION puede cerrar turnos de caja")
	}

	var updated sqlc.CajasTurno
	err := database.WithTxAndAudit(ctx, s.pool, authorID, func(tx pgx.Tx) error {
		qtx := s.db.WithTx(tx)

		caja, err := qtx.GetCajaTurnoByID(ctx, cajaID)
		if err != nil {
			return httputil.NotFound("Turno de caja no encontrado")
		}
		if caja.Estado != "ABIERTA" {
			return httputil.Conflict("El turno de caja ya se encuentra cerrado")
		}

		arqueoRow, err := qtx.GetCajaArqueoByID(ctx, cajaID)
		if err != nil {
			return httputil.Internal(err)
		}

		totalEfectivoEsperado := arqueoRow.BaseInicialEfectivo + arqueoRow.TotalEfectivoRecaudado
		totalTransferenciasEsperado := arqueoRow.TotalTransferenciasRecaudado
		diferencia := req.EfectivoContadoFisico - totalEfectivoEsperado

		var obs pgtype.Text
		if req.Observaciones != nil {
			obs = pgtype.Text{String: *req.Observaciones, Valid: true}
		}

		if err := qtx.CerrarCajaTurno(ctx, sqlc.CerrarCajaTurnoParams{
			ID:                          cajaID,
			UsuarioCierreID:             pgtype.Int8{Int64: authorID, Valid: true},
			TotalEfectivoEsperado:       pgtype.Int8{Int64: totalEfectivoEsperado, Valid: true},
			TotalTransferenciasEsperado: pgtype.Int8{Int64: totalTransferenciasEsperado, Valid: true},
			EfectivoContadoFisico:       pgtype.Int8{Int64: req.EfectivoContadoFisico, Valid: true},
			Diferencia:                  pgtype.Int8{Int64: diferencia, Valid: true},
			Observaciones:               obs,
		}); err != nil {
			return httputil.Internal(err)
		}

		closedCaja, err := qtx.GetCajaTurnoByID(ctx, cajaID)
		if err != nil {
			return httputil.Internal(err)
		}
		updated = closedCaja
		return nil
	})

	return updated, err
}

func (s *Service) ListMetodosPago(ctx context.Context, authorRol string) ([]MetodoPagoDTO, error) {
	if authorRol != "ADMIN" && authorRol != "RECEPCION" && authorRol != "SOCIO" {
		return nil, httputil.Forbidden("No autorizado para consultar métodos de pago")
	}

	rows, err := s.db.ListMetodosPagoActivos(ctx)
	if err != nil {
		return nil, httputil.Internal(err)
	}

	result := make([]MetodoPagoDTO, len(rows))
	for i, r := range rows {
		result[i] = MetodoPagoDTO{
			ID:                 r.ID,
			Codigo:             r.Codigo,
			Nombre:             r.Nombre,
			RequiereReferencia: r.RequiereReferencia,
			EsOnline:           r.EsOnline,
			Activo:             r.Activo,
		}
	}
	return result, nil
}

func (s *Service) CobroMostrador(ctx context.Context, authorID int64, authorRol string, req CobroMostradorRequest) (PagoReciboDTO, error) {
	if authorRol != "ADMIN" && authorRol != "RECEPCION" {
		return PagoReciboDTO{}, httputil.Forbidden("Solo personal ADMIN o RECEPCION puede procesar cobros en mostrador")
	}

	// 1. Validate open cash shift
	cajaAbierta, err := s.db.GetCajaAbierta(ctx)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return PagoReciboDTO{}, httputil.Conflict("No hay turno de caja abierto. Debe abrir caja antes de realizar cobros.")
		}
		return PagoReciboDTO{}, httputil.Internal(err)
	}

	// 2. Validate payment method & reference requirement
	metodos, err := s.db.ListMetodosPagoActivos(ctx)
	if err != nil {
		return PagoReciboDTO{}, httputil.Internal(err)
	}
	var metodoSeleccionado *sqlc.MetodosPago
	for _, m := range metodos {
		if m.ID == req.MetodoPagoID {
			m := m
			metodoSeleccionado = &m
			break
		}
	}
	if metodoSeleccionado == nil {
		return PagoReciboDTO{}, httputil.BadRequest("Método de pago no válido o inactivo")
	}

	if metodoSeleccionado.RequiereReferencia || metodoSeleccionado.Codigo == "BREB" || metodoSeleccionado.Codigo == "NEQUI" || metodoSeleccionado.Codigo == "DAVIPLANTA" || metodoSeleccionado.Codigo == "BANCOLOMBIA" {
		if req.ReferenciaTransaccion == nil || *req.ReferenciaTransaccion == "" {
			return PagoReciboDTO{}, httputil.UnprocessableEntity("El método de pago " + metodoSeleccionado.Nombre + " exige el número de referencia del comprobante")
		}
	}

	var reciboCreado PagoReciboDTO
	err = database.WithTxAndAudit(ctx, s.pool, authorID, func(tx pgx.Tx) error {
		qtx := s.db.WithTx(tx)

		// Generate consecutive
		consAny, err := qtx.GenerarConsecutivoRecibo(ctx)
		if err != nil {
			return httputil.Internal(err)
		}
		consecutivo, _ := consAny.(string)
		if consecutivo == "" {
			consecutivo = "REC-000001"
		}

		var montoTotal int64 = 0
		type itemCalculado struct {
			tipoItem      string
			itemID        int64
			suscripcionID *int64
			productoID    *int64
			descripcion   string
			cantidad      int32
			precioUnit    int64
			subtotal      int64
		}

		var calculados []itemCalculado

		for _, item := range req.Items {
			var subtotal int64
			var precioUnit int64
			var desc string

			if item.TipoItem == "PRODUCTO" {
				// Lock product row
				prod, err := qtx.GetProductoForUpdate(ctx, item.ItemID)
				if err != nil {
					return httputil.NotFound(fmt.Sprintf("Producto con ID %d no encontrado", item.ItemID))
				}
				if prod.StockActual < item.Cantidad {
					return httputil.Conflict(fmt.Sprintf("Stock insuficiente para el producto '%s'. Stock actual: %d, solicitado: %d", prod.Nombre, prod.StockActual, item.Cantidad))
				}
				precioUnit = prod.PrecioVenta
				if item.PrecioUnitario != nil {
					precioUnit = *item.PrecioUnitario
				}
				subtotal = int64(item.Cantidad) * precioUnit
				desc = fmt.Sprintf("Producto: %s (SKU: %s)", prod.Nombre, prod.Sku.String)

				stockAnterior := prod.StockActual
				stockNuevo := stockAnterior - item.Cantidad

				calculados = append(calculados, itemCalculado{
					tipoItem:    "PRODUCTO",
					itemID:      prod.ID,
					productoID:  &prod.ID,
					descripcion: desc,
					cantidad:    item.Cantidad,
					precioUnit:  precioUnit,
					subtotal:    subtotal,
				})

				// Update stock
				if err := qtx.UpdateProductoStock(ctx, sqlc.UpdateProductoStockParams{
					ID:          prod.ID,
					StockActual: stockNuevo,
				}); err != nil {
					return httputil.Internal(err)
				}
			} else if item.TipoItem == "SUSCRIPCION" || item.TipoItem == "INSCRIPCION" {
				if req.ClienteID == nil {
					return httputil.BadRequest("Se requiere especificar el cliente para cobros de suscripción o inscripción")
				}
				plan, err := qtx.GetPlanByID(ctx, item.ItemID)
				if err != nil {
					return httputil.NotFound(fmt.Sprintf("Plan con ID %d no encontrado", item.ItemID))
				}
				precioUnit = plan.PrecioActual
				if item.PrecioUnitario != nil {
					precioUnit = *item.PrecioUnitario
				}
				subtotal = int64(item.Cantidad) * precioUnit
				desc = fmt.Sprintf("Plan / Suscripción: %s", plan.Nombre)

				// Create subscription record
				fechaInicio := time.Now().In(time.FixedZone("America/Bogota", -5*3600))
				diaCorte := calculateDiaCorte(fechaInicio)
				mesesDuracion := int32(1)
				if plan.MesesDuracion.Valid {
					mesesDuracion = plan.MesesDuracion.Int32
				}

				fechaFin, err := qtx.CalcularFechaVencimiento(ctx, sqlc.CalcularFechaVencimientoParams{
					Column1: fechaInicio,
					Column2: diaCorte,
					Column3: mesesDuracion,
				})
				if err != nil {
					return httputil.Internal(err)
				}

				prevSubs, _ := qtx.ListSuscripcionesByClient(ctx, *req.ClienteID)
				esReingreso := len(prevSubs) > 0

				sub, err := qtx.CreateSuscripcion(ctx, sqlc.CreateSuscripcionParams{
					ClienteID:              *req.ClienteID,
					PlanID:                 plan.ID,
					RegistradoPorUsuarioID: authorID,
					PrecioAcordado:         precioUnit,
					MontoInscripcion:       0,
					DiaCorte:               diaCorte,
					FechaInicio:            fechaInicio,
					FechaFin:               pgtype.Date{Time: fechaFin, Valid: true},
					SesionesTotales:        plan.CantidadSesiones,
					SesionesRestantes:      plan.CantidadSesiones,
					EsReingreso:            esReingreso,
					Estado:                 "ACTIVA",
				})
				if err != nil {
					return httputil.Internal(err)
				}

				calculados = append(calculados, itemCalculado{
					tipoItem:      item.TipoItem,
					itemID:        plan.ID,
					suscripcionID: &sub.ID,
					descripcion:   desc,
					cantidad:      item.Cantidad,
					precioUnit:    precioUnit,
					subtotal:      subtotal,
				})
			}
			montoTotal += subtotal
		}

		var clienteIDParam pgtype.Int8
		if req.ClienteID != nil {
			clienteIDParam = pgtype.Int8{Int64: *req.ClienteID, Valid: true}
		}

		var refParam pgtype.Text
		if req.ReferenciaTransaccion != nil {
			refParam = pgtype.Text{String: *req.ReferenciaTransaccion, Valid: true}
		}

		pagoRecibo, err := qtx.CreatePagoRecibo(ctx, sqlc.CreatePagoReciboParams{
			ClienteID:              clienteIDParam,
			CajaTurnoID:            pgtype.Int8{Int64: cajaAbierta.ID, Valid: true},
			MetodoPagoID:           req.MetodoPagoID,
			RegistradoPorUsuarioID: authorID,
			NumeroConsecutivo:      consecutivo,
			ReferenciaTransaccion:  refParam,
			MontoTotal:             montoTotal,
		})
		if err != nil {
			return httputil.Internal(err)
		}

		var detallesDTO []PagoDetalleDTO
		for _, calc := range calculados {
			var suscIDParam pgtype.Int8
			if calc.suscripcionID != nil {
				suscIDParam = pgtype.Int8{Int64: *calc.suscripcionID, Valid: true}
			}
			var prodIDParam pgtype.Int8
			if calc.productoID != nil {
				prodIDParam = pgtype.Int8{Int64: *calc.productoID, Valid: true}
			}

			det, err := qtx.CreatePagoDetalle(ctx, sqlc.CreatePagoDetalleParams{
				PagoID:               pagoRecibo.ID,
				SuscripcionID:        suscIDParam,
				ProductoID:           prodIDParam,
				TipoItem:             calc.tipoItem,
				DescripcionHistorica: calc.descripcion,
				Cantidad:             calc.cantidad,
				PrecioUnitario:       calc.precioUnit,
				Subtotal:             calc.subtotal,
			})
			if err != nil {
				return httputil.Internal(err)
			}

			// If product, record inventory movement
			if calc.tipoItem == "PRODUCTO" && calc.productoID != nil {
				prodAfter, err := qtx.GetProductoForUpdate(ctx, *calc.productoID)
				if err == nil {
					stockAnt := prodAfter.StockActual + calc.cantidad
					_, _ = qtx.CreateInventarioMovimiento(ctx, sqlc.CreateInventarioMovimientoParams{
						ProductoID:     *calc.productoID,
						PagoID:         pgtype.Int8{Int64: pagoRecibo.ID, Valid: true},
						UsuarioID:      authorID,
						TipoMovimiento: "SALIDA_VENTA",
						Cantidad:       calc.cantidad,
						StockAnterior:  stockAnt,
						StockNuevo:     prodAfter.StockActual,
						Observacion:    pgtype.Text{String: "Venta POS Recibo " + consecutivo, Valid: true},
					})
				}
			}

			detallesDTO = append(detallesDTO, PagoDetalleDTO{
				ID:                   det.ID,
				PagoID:               det.PagoID,
				SuscripcionID:        calc.suscripcionID,
				ProductoID:           calc.productoID,
				TipoItem:             det.TipoItem,
				DescripcionHistorica: det.DescripcionHistorica,
				Cantidad:             det.Cantidad,
				PrecioUnitario:       det.PrecioUnitario,
				Subtotal:             det.Subtotal,
			})
		}

		fullRecibo, err := qtx.GetPagoReciboByID(ctx, pagoRecibo.ID)
		if err != nil {
			return httputil.Internal(err)
		}

		var cliNombres, cliApellidos, cliDoc *string
		if fullRecibo.ClienteNombres.Valid {
			cliNombres = &fullRecibo.ClienteNombres.String
		}
		if fullRecibo.ClienteApellidos.Valid {
			cliApellidos = &fullRecibo.ClienteApellidos.String
		}
		if fullRecibo.ClienteDocumento.Valid {
			cliDoc = &fullRecibo.ClienteDocumento.String
		}
		var refStr *string
		if fullRecibo.ReferenciaTransaccion.Valid {
			refStr = &fullRecibo.ReferenciaTransaccion.String
		}
		var motivoAnul *string
		if fullRecibo.MotivoAnulacion.Valid {
			motivoAnul = &fullRecibo.MotivoAnulacion.String
		}
		var fechaAnulStr *string
		if fullRecibo.FechaAnulacion.Valid {
			s := fullRecibo.FechaAnulacion.Time.Format("2006-01-02 15:04:05")
			fechaAnulStr = &s
		}
		var anulPorID *int64
		if fullRecibo.AnuladoPorUsuarioID.Valid {
			anulPorID = &fullRecibo.AnuladoPorUsuarioID.Int64
		}
		var anulPorEmail *string
		if fullRecibo.AnuladoPorEmail.Valid {
			anulPorEmail = &fullRecibo.AnuladoPorEmail.String
		}
		var cajaID *int64
		if fullRecibo.CajaTurnoID.Valid {
			cajaID = &fullRecibo.CajaTurnoID.Int64
		}
		var cliID *int64
		if fullRecibo.ClienteID.Valid {
			cliID = &fullRecibo.ClienteID.Int64
		}

		reciboCreado = PagoReciboDTO{
			ID:                     fullRecibo.ID,
			ClienteID:              cliID,
			CajaTurnoID:            cajaID,
			MetodoPagoID:           fullRecibo.MetodoPagoID,
			RegistradoPorUsuarioID: fullRecibo.RegistradoPorUsuarioID,
			AnuladoPorUsuarioID:    anulPorID,
			NumeroConsecutivo:      fullRecibo.NumeroConsecutivo,
			ReferenciaTransaccion:  refStr,
			MontoTotal:             fullRecibo.MontoTotal,
			Estado:                 fullRecibo.Estado,
			MotivoAnulacion:        motivoAnul,
			FechaPago:              fullRecibo.FechaPago.Format("2006-01-02 15:04:05"),
			FechaAnulacion:         fechaAnulStr,
			ClienteNombres:         cliNombres,
			ClienteApellidos:       cliApellidos,
			ClienteDocumento:       cliDoc,
			MetodoPagoNombre:       fullRecibo.MetodoPagoNombre,
			RegistradoPorEmail:     fullRecibo.RegistradoPorEmail,
			AnuladoPorEmail:        anulPorEmail,
			Detalles:               detallesDTO,
		}

		return nil
	})

	return reciboCreado, err
}

func (s *Service) GetPagoReciboByID(ctx context.Context, authorRol string, reciboID int64) (PagoReciboDTO, error) {
	if authorRol != "ADMIN" && authorRol != "RECEPCION" && authorRol != "SOCIO" {
		return PagoReciboDTO{}, httputil.Forbidden("No autorizado para consultar recibos")
	}

	recibo, err := s.db.GetPagoReciboByID(ctx, reciboID)
	if err != nil {
		return PagoReciboDTO{}, httputil.NotFound("Recibo de pago no encontrado")
	}

	detRows, err := s.db.ListPagoDetallesByReciboID(ctx, reciboID)
	if err != nil {
		return PagoReciboDTO{}, httputil.Internal(err)
	}

	detalles := make([]PagoDetalleDTO, len(detRows))
	for i, d := range detRows {
		var suscID, prodID *int64
		if d.SuscripcionID.Valid {
			suscID = &d.SuscripcionID.Int64
		}
		if d.ProductoID.Valid {
			prodID = &d.ProductoID.Int64
		}
		detalles[i] = PagoDetalleDTO{
			ID:                   d.ID,
			PagoID:               d.PagoID,
			SuscripcionID:        suscID,
			ProductoID:           prodID,
			TipoItem:             d.TipoItem,
			DescripcionHistorica: d.DescripcionHistorica,
			Cantidad:             d.Cantidad,
			PrecioUnitario:       d.PrecioUnitario,
			Subtotal:             d.Subtotal,
		}
	}

	var cliNombres, cliApellidos, cliDoc *string
	if recibo.ClienteNombres.Valid {
		cliNombres = &recibo.ClienteNombres.String
	}
	if recibo.ClienteApellidos.Valid {
		cliApellidos = &recibo.ClienteApellidos.String
	}
	if recibo.ClienteDocumento.Valid {
		cliDoc = &recibo.ClienteDocumento.String
	}
	var refStr *string
	if recibo.ReferenciaTransaccion.Valid {
		refStr = &recibo.ReferenciaTransaccion.String
	}
	var motivoAnul *string
	if recibo.MotivoAnulacion.Valid {
		motivoAnul = &recibo.MotivoAnulacion.String
	}
	var fechaAnulStr *string
	if recibo.FechaAnulacion.Valid {
		s := recibo.FechaAnulacion.Time.Format("2006-01-02 15:04:05")
		fechaAnulStr = &s
	}
	var anulPorID *int64
	if recibo.AnuladoPorUsuarioID.Valid {
		anulPorID = &recibo.AnuladoPorUsuarioID.Int64
	}
	var anulPorEmail *string
	if recibo.AnuladoPorEmail.Valid {
		anulPorEmail = &recibo.AnuladoPorEmail.String
	}
	var cajaID *int64
	if recibo.CajaTurnoID.Valid {
		cajaID = &recibo.CajaTurnoID.Int64
	}
	var cliID *int64
	if recibo.ClienteID.Valid {
		cliID = &recibo.ClienteID.Int64
	}

	return PagoReciboDTO{
		ID:                     recibo.ID,
		ClienteID:              cliID,
		CajaTurnoID:            cajaID,
		MetodoPagoID:           recibo.MetodoPagoID,
		RegistradoPorUsuarioID: recibo.RegistradoPorUsuarioID,
		AnuladoPorUsuarioID:    anulPorID,
		NumeroConsecutivo:      recibo.NumeroConsecutivo,
		ReferenciaTransaccion:  refStr,
		MontoTotal:             recibo.MontoTotal,
		Estado:                 recibo.Estado,
		MotivoAnulacion:        motivoAnul,
		FechaPago:              recibo.FechaPago.Format("2006-01-02 15:04:05"),
		FechaAnulacion:         fechaAnulStr,
		ClienteNombres:         cliNombres,
		ClienteApellidos:       cliApellidos,
		ClienteDocumento:       cliDoc,
		MetodoPagoNombre:       recibo.MetodoPagoNombre,
		RegistradoPorEmail:     recibo.RegistradoPorEmail,
		AnuladoPorEmail:        anulPorEmail,
		Detalles:               detalles,
	}, nil
}

func (s *Service) GetReciboPDF(ctx context.Context, authorRol string, reciboID int64) ([]byte, string, error) {
	if authorRol != "ADMIN" && authorRol != "RECEPCION" && authorRol != "SOCIO" {
		return nil, "", httputil.Forbidden("No autorizado para descargar PDF de recibos")
	}

	recibo, err := s.GetPagoReciboByID(ctx, authorRol, reciboID)
	if err != nil {
		return nil, "", err
	}

	negocio, err := s.db.GetConfiguracionNegocio(ctx)
	gymNombre := "Apex Gym ERP"
	gymNIT := "900123456-7"
	gymDir := "Calle Principal # 45-67, Bogotá"
	gymTel := "+57 300 1234567"
	if err == nil {
		gymNombre = negocio.NombreComercial
		gymNIT = negocio.Nit
		gymDir = negocio.Direccion
		gymTel = negocio.Telefono
	}

	var itemsPDF []pdf.ItemReceipt
	for _, d := range recibo.Detalles {
		itemsPDF = append(itemsPDF, pdf.ItemReceipt{
			Descripcion: d.DescripcionHistorica,
			Cantidad:    int(d.Cantidad),
			PrecioUnit:  d.PrecioUnitario,
			Subtotal:    d.Subtotal,
		})
	}

	fechaTime, _ := time.Parse("2006-01-02 15:04:05", recibo.FechaPago)

	pdfBytes, err := pdf.GenerateReceiptPDF(pdf.ReceiptData{
		Consecutivo:      recibo.NumeroConsecutivo,
		Fecha:            fechaTime,
		GymNombre:        gymNombre,
		GymNIT:           gymNIT,
		GymDireccion:     gymDir,
		GymTelefono:      gymTel,
		ClienteNombres:   derefStr(recibo.ClienteNombres),
		ClienteApellidos: derefStr(recibo.ClienteApellidos),
		ClienteDocumento: derefStr(recibo.ClienteDocumento),
		ClienteTelefono:  "",
		MetodoPago:       recibo.MetodoPagoNombre,
		Referencia:       recibo.ReferenciaTransaccion,
		MontoTotal:       recibo.MontoTotal,
		CajeroEmail:      recibo.RegistradoPorEmail,
		Estado:           recibo.Estado,
		MotivoAnulacion:  recibo.MotivoAnulacion,
		Items:            itemsPDF,
	})
	if err != nil {
		return nil, "", httputil.Internal(err)
	}

	filename := fmt.Sprintf("recibo-%s.pdf", recibo.NumeroConsecutivo)
	return pdfBytes, filename, nil
}

func (s *Service) AnularPago(ctx context.Context, authorID int64, authorRol string, reciboID int64, req AnularPagoRequest) error {
	if authorRol != "ADMIN" {
		return httputil.Forbidden("La anulación de recibos está restringida exclusivamente al rol ADMIN")
	}

	recibo, err := s.db.GetPagoReciboByID(ctx, reciboID)
	if err != nil {
		return httputil.NotFound("Recibo de pago no encontrado")
	}
	if recibo.Estado == "ANULADO" {
		return httputil.Conflict("El recibo ya se encuentra anulado")
	}

	detRows, err := s.db.ListPagoDetallesByReciboID(ctx, reciboID)
	if err != nil {
		return httputil.Internal(err)
	}

	return database.WithTxAndAudit(ctx, s.pool, authorID, func(tx pgx.Tx) error {
		qtx := s.db.WithTx(tx)

		// Update receipt to ANULADO
		if err := qtx.AnularPagoRecibo(ctx, sqlc.AnularPagoReciboParams{
			ID:                  reciboID,
			MotivoAnulacion:     pgtype.Text{String: req.MotivoAnulacion, Valid: true},
			AnuladoPorUsuarioID: pgtype.Int8{Int64: authorID, Valid: true},
		}); err != nil {
			return httputil.Internal(err)
		}

		// Revert stock for products and cancel subscription if any
		for _, det := range detRows {
			if det.ProductoID.Valid {
				prodID := det.ProductoID.Int64
				prod, err := qtx.GetProductoForUpdate(ctx, prodID)
				if err != nil {
					continue
				}
				stockAnt := prod.StockActual
				stockNuevo := stockAnt + det.Cantidad

				if err := qtx.UpdateProductoStock(ctx, sqlc.UpdateProductoStockParams{
					ID:          prodID,
					StockActual: stockNuevo,
				}); err != nil {
					return httputil.Internal(err)
				}

				_, _ = qtx.CreateInventarioMovimiento(ctx, sqlc.CreateInventarioMovimientoParams{
					ProductoID:     prodID,
					PagoID:         pgtype.Int8{Int64: reciboID, Valid: true},
					UsuarioID:      authorID,
					TipoMovimiento: "ENTRADA_REVERSO",
					Cantidad:       det.Cantidad,
					StockAnterior:  stockAnt,
					StockNuevo:     stockNuevo,
					Observacion:    pgtype.Text{String: "Anulación recibo " + recibo.NumeroConsecutivo + ": " + req.MotivoAnulacion, Valid: true},
				})
			}
			if det.SuscripcionID.Valid {
				suscID := det.SuscripcionID.Int64
				_ = qtx.UpdateSuscripcionEstado(ctx, sqlc.UpdateSuscripcionEstadoParams{
					ID:     suscID,
					Estado: "CANCELADA",
				})
			}
		}

		return nil
	})
}

func calculateDiaCorte(fechaInicio time.Time) int32 {
	mes := fechaInicio.Month()
	dia := fechaInicio.Day()
	if mes == time.February && (dia == 28 || dia == 29) {
		return 28
	}
	if dia > 28 {
		return 28
	}
	return int32(dia)
}

func derefStr(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
