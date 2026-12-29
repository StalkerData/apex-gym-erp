package configuracion

import (
	"context"
	"mime/multipart"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/apex-gym-erp/backend/internal/platform/database"
	"github.com/apex-gym-erp/backend/internal/platform/database/sqlc"
	"github.com/apex-gym-erp/backend/internal/platform/httputil"
	"github.com/apex-gym-erp/backend/internal/platform/storage"
)

type Service struct {
	db      *sqlc.Queries
	pool    *pgxpool.Pool
	storage storage.FileStorage
}

func NewService(db *sqlc.Queries, pool *pgxpool.Pool, st storage.FileStorage) *Service {
	return &Service{db: db, pool: pool, storage: st}
}

func (s *Service) GetNegocio(ctx context.Context) (sqlc.ConfiguracionNegocio, error) {
	return s.db.GetConfiguracionNegocio(ctx)
}

func (s *Service) UpdateNegocio(ctx context.Context, authorID int64, authorRol string, req UpdateNegocioRequest) error {
	if authorRol != "ADMIN" {
		return httputil.Forbidden("Solo el Administrador puede modificar la configuración del negocio")
	}

	var pieRecibo pgtype.Text
	if req.TextoPieRecibo != nil && *req.TextoPieRecibo != "" {
		pieRecibo = pgtype.Text{String: *req.TextoPieRecibo, Valid: true}
	}

	return database.WithTxAndAudit(ctx, s.pool, authorID, func(tx pgx.Tx) error {
		qtx := s.db.WithTx(tx)
		return qtx.UpdateConfiguracionNegocio(ctx, sqlc.UpdateConfiguracionNegocioParams{
			NombreComercial: req.NombreComercial,
			Nit:             req.Nit,
			Direccion:       req.Direccion,
			Telefono:        req.Telefono,
			EmailContacto:   req.EmailContacto,
			TextoHabeasData: req.TextoHabeasData,
			TextoPieRecibo:  pieRecibo,
		})
	})
}

func (s *Service) UploadLogo(ctx context.Context, authorID int64, authorRol string, file multipart.File, header *multipart.FileHeader) (string, error) {
	if authorRol != "ADMIN" {
		return "", httputil.Forbidden("Solo el Administrador puede subir el logo del negocio")
	}

	logoURL, err := s.storage.SaveImage(file, header)
	if err != nil {
		return "", httputil.BadRequest(err.Error())
	}

	err = database.WithTxAndAudit(ctx, s.pool, authorID, func(tx pgx.Tx) error {
		qtx := s.db.WithTx(tx)
		return qtx.UpdateLogoURL(ctx, pgtype.Text{String: logoURL, Valid: true})
	})

	if err != nil {
		return "", err
	}

	return logoURL, nil
}

func (s *Service) ListParametros(ctx context.Context) ([]sqlc.ParametrosSistema, error) {
	return s.db.ListParametrosSistema(ctx)
}

func (s *Service) UpsertParametro(ctx context.Context, authorID int64, authorRol string, req UpsertParametroRequest) error {
	if authorRol != "ADMIN" {
		return httputil.Forbidden("Solo el Administrador puede gestionar los parámetros del sistema")
	}

	return database.WithTxAndAudit(ctx, s.pool, authorID, func(tx pgx.Tx) error {
		qtx := s.db.WithTx(tx)

		if req.Activo {
			if err := qtx.DeactivateAllParametros(ctx); err != nil {
				return httputil.Internal(err)
			}
		}

		_, err := qtx.CreateParametroSistema(ctx, sqlc.CreateParametroSistemaParams{
			AnioVigencia:               req.AnioVigencia,
			Smmlv:                      req.Smmlv,
			AuxilioTransporte:          req.AuxilioTransporte,
			HorasMaxSemanales:          req.HorasMaxSemanales,
			PorcentajeSaludEmpleado:    numericFromFloat(req.PorcentajeSaludEmpleado),
			PorcentajePensionEmpleado:  numericFromFloat(req.PorcentajePensionEmpleado),
			PorcentajeSaludEmpleador:   numericFromFloat(req.PorcentajeSaludEmpleador),
			PorcentajePensionEmpleador: numericFromFloat(req.PorcentajePensionEmpleador),
			DiasAlertaPorVencer:        req.DiasAlertaPorVencer,
			PrefijoRecibos:             req.PrefijoRecibos,
			ValorInscripcionDefault:    req.ValorInscripcionDefault,
			Activo:                     req.Activo,
		})
		if err != nil {
			return httputil.Conflict("Ya existe un parámetro para este año o datos inválidos")
		}

		return nil
	})
}

func numericFromFloat(f float64) pgtype.Numeric {
	var num pgtype.Numeric
	_ = num.Scan(f)
	return num
}
