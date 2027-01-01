package pagos

import (
	"context"
	"errors"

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
