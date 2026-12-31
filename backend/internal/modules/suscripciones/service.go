package suscripciones

import (
	"context"
	"time"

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

func CalculateDiaCorte(fechaInicio time.Time) int32 {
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

func (s *Service) ListSuscripciones(ctx context.Context, estado *string, clienteID *int64, limite, desplazamiento int32) ([]sqlc.ListSuscripcionesRow, error) {
	var nEstado pgtype.Text
	if estado != nil && *estado != "" {
		nEstado = pgtype.Text{String: *estado, Valid: true}
	}
	var nClienteID pgtype.Int8
	if clienteID != nil {
		nClienteID = pgtype.Int8{Int64: *clienteID, Valid: true}
	}
	if limite <= 0 {
		limite = 50
	}
	return s.db.ListSuscripciones(ctx, sqlc.ListSuscripcionesParams{
		Estado:         nEstado,
		ClienteID:      nClienteID,
		Limite:         limite,
		Desplazamiento: desplazamiento,
	})
}

func (s *Service) GetSuscripcionByID(ctx context.Context, id int64) (sqlc.GetSuscripcionByIDRow, error) {
	sub, err := s.db.GetSuscripcionByID(ctx, id)
	if err != nil {
		return sqlc.GetSuscripcionByIDRow{}, httputil.NotFound("Suscripción no encontrada")
	}
	return sub, nil
}

func (s *Service) CreateSuscripcion(ctx context.Context, authorID int64, authorRol string, req CreateSuscripcionRequest) (sqlc.Suscripcione, error) {
	if authorRol != "ADMIN" && authorRol != "RECEPCION" {
		return sqlc.Suscripcione{}, httputil.Forbidden("No tiene permisos para asignar suscripciones")
	}

	fechaInicio, err := time.Parse("2006-01-02", req.FechaInicio)
	if err != nil {
		return sqlc.Suscripcione{}, httputil.BadRequest("Fecha de inicio inválida (use YYYY-MM-DD)")
	}

	plan, err := s.db.GetPlanByID(ctx, req.PlanID)
	if err != nil {
		return sqlc.Suscripcione{}, httputil.NotFound("Plan no encontrado")
	}

	diaCorte := CalculateDiaCorte(fechaInicio)

	var mesesDuracion int32 = 1
	if plan.MesesDuracion.Valid {
		mesesDuracion = plan.MesesDuracion.Int32
	}

	fechaFin, err := s.db.CalcularFechaVencimiento(ctx, sqlc.CalcularFechaVencimientoParams{
		Column1: fechaInicio,
		Column2: diaCorte,
		Column3: mesesDuracion,
	})
	if err != nil {
		return sqlc.Suscripcione{}, httputil.Internal(err)
	}

	montoInscripcion := int64(0)
	if req.MontoInscripcion != nil {
		montoInscripcion = *req.MontoInscripcion
	}

	prevSubs, err := s.db.ListSuscripcionesByClient(ctx, req.ClienteID)
	esReingreso := err == nil && len(prevSubs) > 0

	var created sqlc.Suscripcione
	err = database.WithTxAndAudit(ctx, s.pool, authorID, func(tx pgx.Tx) error {
		qtx := s.db.WithTx(tx)
		sub, txErr := qtx.CreateSuscripcion(ctx, sqlc.CreateSuscripcionParams{
			ClienteID:              req.ClienteID,
			PlanID:                 req.PlanID,
			RegistradoPorUsuarioID: authorID,
			PrecioAcordado:         plan.PrecioActual,
			MontoInscripcion:       montoInscripcion,
			DiaCorte:               diaCorte,
			FechaInicio:            fechaInicio,
			FechaFin:               pgtype.Date{Time: fechaFin, Valid: true},
			SesionesTotales:        plan.CantidadSesiones,
			SesionesRestantes:      plan.CantidadSesiones,
			EsReingreso:            esReingreso,
			Estado:                 "ACTIVA",
		})
		if txErr != nil {
			return httputil.Internal(txErr)
		}
		created = sub
		return nil
	})

	return created, err
}

func (s *Service) RenovarSuscripcion(ctx context.Context, authorID int64, authorRol string, suscripcionID int64, req RenovarSuscripcionRequest) (sqlc.Suscripcione, error) {
	if authorRol != "ADMIN" && authorRol != "RECEPCION" {
		return sqlc.Suscripcione{}, httputil.Forbidden("No tiene permisos para renovar suscripciones")
	}

	current, err := s.db.GetSuscripcionByID(ctx, suscripcionID)
	if err != nil {
		return sqlc.Suscripcione{}, httputil.NotFound("Suscripción no encontrada")
	}

	planID := current.PlanID
	if req.PlanID != nil {
		planID = *req.PlanID
	}

	plan, err := s.db.GetPlanByID(ctx, planID)
	if err != nil {
		return sqlc.Suscripcione{}, httputil.NotFound("Plan no encontrado")
	}

	hoy := time.Now().Truncate(24 * time.Hour)
	nuevaFechaInicio := hoy
	if (current.Estado == "ACTIVA" || current.Estado == "POR_VENCER") && current.FechaFin.Valid && current.FechaFin.Time.After(hoy) {
		nuevaFechaInicio = current.FechaFin.Time.AddDate(0, 0, 1)
	}

	var mesesDuracion int32 = 1
	if plan.MesesDuracion.Valid {
		mesesDuracion = plan.MesesDuracion.Int32
	}

	diaCorte := CalculateDiaCorte(nuevaFechaInicio)
	fechaFin, err := s.db.CalcularFechaVencimiento(ctx, sqlc.CalcularFechaVencimientoParams{
		Column1: nuevaFechaInicio,
		Column2: diaCorte,
		Column3: mesesDuracion,
	})
	if err != nil {
		return sqlc.Suscripcione{}, httputil.Internal(err)
	}

	var updated sqlc.Suscripcione
	err = database.WithTxAndAudit(ctx, s.pool, authorID, func(tx pgx.Tx) error {
		qtx := s.db.WithTx(tx)
		upd, txErr := qtx.RenovarSuscripcion(ctx, sqlc.RenovarSuscripcionParams{
			ID:             suscripcionID,
			FechaFin:       pgtype.Date{Time: fechaFin, Valid: true},
			PrecioAcordado: plan.PrecioActual,
		})
		if txErr != nil {
			return httputil.Internal(txErr)
		}
		updated = upd
		return nil
	})

	return updated, err
}

func (s *Service) UpdateEstado(ctx context.Context, authorID int64, authorRol string, suscripcionID int64, estado string) error {
	if authorRol != "ADMIN" && authorRol != "RECEPCION" {
		return httputil.Forbidden("No tiene permisos para modificar estado de suscripción")
	}

	return database.WithTxAndAudit(ctx, s.pool, authorID, func(tx pgx.Tx) error {
		qtx := s.db.WithTx(tx)
		return qtx.UpdateSuscripcionEstado(ctx, sqlc.UpdateSuscripcionEstadoParams{
			ID:     suscripcionID,
			Estado: estado,
		})
	})
}
