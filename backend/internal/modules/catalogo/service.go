package catalogo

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

func ValidatePlanModalidad(req CreatePlanRequest) error {
	switch req.Modalidad {
	case "PERIODO":
		if req.MesesDuracion == nil || *req.MesesDuracion <= 0 {
			return httputil.BadRequest("El plan modalidad PERIODO requiere meses_duracion válido")
		}
	case "SESIONES":
		if req.CantidadSesiones == nil || *req.CantidadSesiones <= 0 {
			return httputil.BadRequest("El plan modalidad SESIONES requiere cantidad_sesiones válido")
		}
	case "PRUEBA":
		if req.DiasDuracion == nil || *req.DiasDuracion <= 0 || req.PrecioActual != 0 || req.AplicaInscripcion {
			return httputil.BadRequest("El plan modalidad PRUEBA requiere dias_duracion válido, precio_actual = 0 y aplica_inscripcion = false")
		}
	default:
		return httputil.BadRequest("Modalidad de plan inválida")
	}
	return nil
}

func (s *Service) ListDisciplinas(ctx context.Context, soloActivas bool) ([]sqlc.Disciplina, error) {
	var nActivo pgtype.Bool
	if soloActivas {
		nActivo = pgtype.Bool{Bool: true, Valid: true}
	}
	return s.db.ListDisciplinas(ctx, nActivo)
}

func (s *Service) CreateDisciplina(ctx context.Context, authorID int64, authorRol string, req CreateDisciplinaRequest) (sqlc.Disciplina, error) {
	if authorRol != "ADMIN" {
		return sqlc.Disciplina{}, httputil.Forbidden("Solo el Administrador puede crear disciplinas")
	}

	var desc, horario pgtype.Text
	if req.Descripcion != nil {
		desc = pgtype.Text{String: *req.Descripcion, Valid: true}
	}
	if req.HorarioGeneral != nil {
		horario = pgtype.Text{String: *req.HorarioGeneral, Valid: true}
	}
	activo := true
	if req.Activo != nil {
		activo = *req.Activo
	}

	var created sqlc.Disciplina
	err := database.WithTxAndAudit(ctx, s.pool, authorID, func(tx pgx.Tx) error {
		qtx := s.db.WithTx(tx)
		d, txErr := qtx.CreateDisciplina(ctx, sqlc.CreateDisciplinaParams{
			Nombre:         req.Nombre,
			Descripcion:    desc,
			HorarioGeneral: horario,
			Activo:         activo,
		})
		if txErr != nil {
			return httputil.Conflict("Ya existe una disciplina con ese nombre o datos inválidos")
		}
		created = d
		return nil
	})

	return created, err
}

func (s *Service) UpdateDisciplina(ctx context.Context, authorID int64, authorRol string, id int64, req UpdateDisciplinaRequest) error {
	if authorRol != "ADMIN" {
		return httputil.Forbidden("Solo el Administrador puede modificar disciplinas")
	}

	var desc, horario pgtype.Text
	if req.Descripcion != nil {
		desc = pgtype.Text{String: *req.Descripcion, Valid: true}
	}
	if req.HorarioGeneral != nil {
		horario = pgtype.Text{String: *req.HorarioGeneral, Valid: true}
	}

	return database.WithTxAndAudit(ctx, s.pool, authorID, func(tx pgx.Tx) error {
		qtx := s.db.WithTx(tx)
		return qtx.UpdateDisciplina(ctx, sqlc.UpdateDisciplinaParams{
			ID:             id,
			Nombre:         req.Nombre,
			Descripcion:    desc,
			HorarioGeneral: horario,
			Activo:         req.Activo,
		})
	})
}

type PlanWithDisciplinasDTO struct {
	sqlc.Plane
	Disciplinas []sqlc.ListPlanDisciplinasRow `json:"disciplinas"`
}

func (s *Service) ListPlanes(ctx context.Context, soloActivos bool) ([]PlanWithDisciplinasDTO, error) {
	var nActivo pgtype.Bool
	if soloActivos {
		nActivo = pgtype.Bool{Bool: true, Valid: true}
	}
	planes, err := s.db.ListPlanes(ctx, nActivo)
	if err != nil {
		return nil, httputil.Internal(err)
	}

	result := make([]PlanWithDisciplinasDTO, len(planes))
	for i, p := range planes {
		disc, _ := s.db.ListPlanDisciplinas(ctx, p.ID)
		result[i] = PlanWithDisciplinasDTO{
			Plane:       p,
			Disciplinas: disc,
		}
	}
	return result, nil
}

func (s *Service) CreatePlan(ctx context.Context, authorID int64, authorRol string, req CreatePlanRequest) (sqlc.Plane, error) {
	if authorRol != "ADMIN" {
		return sqlc.Plane{}, httputil.Forbidden("Solo el Administrador puede crear planes")
	}

	if err := ValidatePlanModalidad(req); err != nil {
		return sqlc.Plane{}, err
	}

	var desc pgtype.Text
	if req.Descripcion != nil {
		desc = pgtype.Text{String: *req.Descripcion, Valid: true}
	}
	var meses pgtype.Int4
	if req.MesesDuracion != nil {
		meses = pgtype.Int4{Int32: *req.MesesDuracion, Valid: true}
	}
	var dias pgtype.Int4
	if req.DiasDuracion != nil {
		dias = pgtype.Int4{Int32: *req.DiasDuracion, Valid: true}
	}
	var sesiones pgtype.Int4
	if req.CantidadSesiones != nil {
		sesiones = pgtype.Int4{Int32: *req.CantidadSesiones, Valid: true}
	}

	var createdPlan sqlc.Plane
	err := database.WithTxAndAudit(ctx, s.pool, authorID, func(tx pgx.Tx) error {
		qtx := s.db.WithTx(tx)
		p, txErr := qtx.CreatePlan(ctx, sqlc.CreatePlanParams{
			Nombre:            req.Nombre,
			Descripcion:       desc,
			Modalidad:         req.Modalidad,
			MesesDuracion:     meses,
			DiasDuracion:      dias,
			CantidadSesiones:  sesiones,
			PrecioActual:      req.PrecioActual,
			AplicaInscripcion: req.AplicaInscripcion,
			VisibleEnWeb:      req.VisibleEnWeb,
			Activo:            req.Activo,
		})
		if txErr != nil {
			return httputil.Conflict("Ya existe un plan con ese nombre o datos inválidos")
		}
		createdPlan = p

		for _, d := range req.Disciplinas {
			if err := qtx.InsertPlanDisciplina(ctx, sqlc.InsertPlanDisciplinaParams{
				PlanID:            p.ID,
				DisciplinaID:      d.DisciplinaID,
				DetalleFrecuencia: d.DetalleFrecuencia,
			}); err != nil {
				return httputil.Internal(err)
			}
		}

		return nil
	})

	return createdPlan, err
}

func (s *Service) UpdatePlan(ctx context.Context, authorID int64, authorRol string, id int64, req UpdatePlanRequest) error {
	if authorRol != "ADMIN" {
		return httputil.Forbidden("Solo el Administrador puede modificar planes")
	}

	if err := ValidatePlanModalidad(CreatePlanRequest(req)); err != nil {
		return err
	}

	var desc pgtype.Text
	if req.Descripcion != nil {
		desc = pgtype.Text{String: *req.Descripcion, Valid: true}
	}
	var meses pgtype.Int4
	if req.MesesDuracion != nil {
		meses = pgtype.Int4{Int32: *req.MesesDuracion, Valid: true}
	}
	var dias pgtype.Int4
	if req.DiasDuracion != nil {
		dias = pgtype.Int4{Int32: *req.DiasDuracion, Valid: true}
	}
	var sesiones pgtype.Int4
	if req.CantidadSesiones != nil {
		sesiones = pgtype.Int4{Int32: *req.CantidadSesiones, Valid: true}
	}

	return database.WithTxAndAudit(ctx, s.pool, authorID, func(tx pgx.Tx) error {
		qtx := s.db.WithTx(tx)
		if err := qtx.UpdatePlan(ctx, sqlc.UpdatePlanParams{
			ID:                id,
			Nombre:            req.Nombre,
			Descripcion:       desc,
			Modalidad:         req.Modalidad,
			MesesDuracion:     meses,
			DiasDuracion:      dias,
			CantidadSesiones:  sesiones,
			PrecioActual:      req.PrecioActual,
			AplicaInscripcion: req.AplicaInscripcion,
			VisibleEnWeb:      req.VisibleEnWeb,
			Activo:            req.Activo,
		}); err != nil {
			return httputil.Internal(err)
		}

		if err := qtx.DeletePlanDisciplinas(ctx, id); err != nil {
			return httputil.Internal(err)
		}
		for _, d := range req.Disciplinas {
			if err := qtx.InsertPlanDisciplina(ctx, sqlc.InsertPlanDisciplinaParams{
				PlanID:            id,
				DisciplinaID:      d.DisciplinaID,
				DetalleFrecuencia: d.DetalleFrecuencia,
			}); err != nil {
				return httputil.Internal(err)
			}
		}

		return nil
	})
}

func (s *Service) SchedulePriceHike(ctx context.Context, authorID int64, authorRol string, planID int64, req CreatePriceHistoryRequest) (sqlc.PlanesHistorialPrecio, error) {
	if authorRol != "ADMIN" {
		return sqlc.PlanesHistorialPrecio{}, httputil.Forbidden("Solo el Administrador puede programar alzas de precios")
	}

	fechaApp, err := time.Parse("2006-01-02", req.FechaAplicacion)
	if err != nil {
		return sqlc.PlanesHistorialPrecio{}, httputil.BadRequest("Formato de fecha inválido (use YYYY-MM-DD)")
	}

	if fechaApp.Before(time.Now().Truncate(24 * time.Hour)) {
		return sqlc.PlanesHistorialPrecio{}, httputil.BadRequest("La fecha de aplicación debe ser futura")
	}

	var createdHistory sqlc.PlanesHistorialPrecio
	err = database.WithTxAndAudit(ctx, s.pool, authorID, func(tx pgx.Tx) error {
		qtx := s.db.WithTx(tx)
		h, txErr := qtx.CreatePlanPriceHistory(ctx, sqlc.CreatePlanPriceHistoryParams{
			PlanID:                 planID,
			ProgramadoPorUsuarioID: authorID,
			PrecioNuevo:            req.PrecioNuevo,
			FechaAplicacion:        fechaApp,
		})
		if txErr != nil {
			return httputil.Internal(txErr)
		}
		createdHistory = sqlc.PlanesHistorialPrecio{
			ID:                     h.ID,
			PlanID:                 h.PlanID,
			ProgramadoPorUsuarioID: h.ProgramadoPorUsuarioID,
			PrecioNuevo:            h.PrecioNuevo,
			FechaAplicacion:        h.FechaAplicacion,
			Aplicado:               h.Aplicado,
			FechaCreacion:          h.FechaCreacion,
		}
		return nil
	})

	return createdHistory, err
}

func (s *Service) ListPriceHistory(ctx context.Context, planID int64) ([]sqlc.PlanesHistorialPrecio, error) {
	return s.db.ListPlanPriceHistory(ctx, planID)
}
