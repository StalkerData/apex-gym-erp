package clientes

import (
	"context"
	"mime/multipart"
	"time"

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

func (s *Service) ListClients(ctx context.Context, activo *bool, busqueda *string, limite, desplazamiento int32) ([]sqlc.Cliente, error) {
	var nActivo pgtype.Bool
	if activo != nil {
		nActivo = pgtype.Bool{Bool: *activo, Valid: true}
	}
	var nBusqueda pgtype.Text
	if busqueda != nil && *busqueda != "" {
		nBusqueda = pgtype.Text{String: *busqueda, Valid: true}
	}
	if limite <= 0 {
		limite = 50
	}
	return s.db.ListClients(ctx, sqlc.ListClientsParams{
		Activo:         nActivo,
		Busqueda:       nBusqueda,
		Limite:         limite,
		Desplazamiento: desplazamiento,
	})
}

func (s *Service) GetClientByID(ctx context.Context, id int64) (sqlc.Cliente, error) {
	client, err := s.db.GetClientByID(ctx, id)
	if err != nil {
		return sqlc.Cliente{}, httputil.NotFound("Cliente no encontrado")
	}
	return client, nil
}

func (s *Service) CreateClient(ctx context.Context, authorID int64, authorRol string, req CreateClientRequest) (sqlc.Cliente, error) {
	if authorRol != "ADMIN" && authorRol != "RECEPCION" {
		return sqlc.Cliente{}, httputil.Forbidden("No tiene permisos para registrar clientes")
	}

	if !req.HabeasDataAceptado && (req.HabeasDataAceptadoEn == nil || *req.HabeasDataAceptadoEn == "") {
		return sqlc.Cliente{}, httputil.BadRequest("La aceptación de Habeas Data es obligatoria (Ley 1581)")
	}

	existing, err := s.db.GetClientByDocument(ctx, sqlc.GetClientByDocumentParams{
		TipoDocumento:   req.TipoDocumento,
		NumeroDocumento: req.NumeroDocumento,
	})
	if err == nil && existing.ID != 0 {
		return sqlc.Cliente{}, httputil.Conflict("Ya existe un cliente con este tipo y número de documento")
	}

	var fechaNac pgtype.Date
	if req.FechaNacimiento != nil && *req.FechaNacimiento != "" {
		t, err := time.Parse("2006-01-02", *req.FechaNacimiento)
		if err == nil {
			fechaNac = pgtype.Date{Time: t, Valid: true}
		}
	}

	habeasDate := time.Now()
	if req.HabeasDataAceptadoEn != nil && *req.HabeasDataAceptadoEn != "" {
		if parsed, err := time.Parse(time.RFC3339, *req.HabeasDataAceptadoEn); err == nil {
			habeasDate = parsed
		} else if parsedDate, err := time.Parse("2006-01-02", *req.HabeasDataAceptadoEn); err == nil {
			habeasDate = parsedDate
		}
	}

	var created sqlc.Cliente
	err = database.WithTxAndAudit(ctx, s.pool, authorID, func(tx pgx.Tx) error {
		qtx := s.db.WithTx(tx)
		c, txErr := qtx.CreateClient(ctx, sqlc.CreateClientParams{
			UsuarioID:            pgtype.Int8{Valid: false},
			TipoDocumento:        req.TipoDocumento,
			NumeroDocumento:      req.NumeroDocumento,
			Nombres:              req.Nombres,
			Apellidos:            req.Apellidos,
			Telefono:             req.Telefono,
			Email:                req.Email,
			FechaNacimiento:      fechaNac,
			HabeasDataAceptadoEn: habeasDate,
			Activo:               true,
		})
		if txErr != nil {
			return httputil.Conflict("Conflicto al crear cliente (documento o email duplicado)")
		}
		created = c
		return nil
	})

	return created, err
}

func (s *Service) UpdateClient(ctx context.Context, authorID int64, authorRol string, id int64, req UpdateClientRequest) error {
	if authorRol != "ADMIN" && authorRol != "RECEPCION" {
		return httputil.Forbidden("No tiene permisos para modificar clientes")
	}

	var fechaNac pgtype.Date
	if req.FechaNacimiento != nil && *req.FechaNacimiento != "" {
		t, err := time.Parse("2006-01-02", *req.FechaNacimiento)
		if err == nil {
			fechaNac = pgtype.Date{Time: t, Valid: true}
		}
	}

	return database.WithTxAndAudit(ctx, s.pool, authorID, func(tx pgx.Tx) error {
		qtx := s.db.WithTx(tx)
		return qtx.UpdateClient(ctx, sqlc.UpdateClientParams{
			ID:              id,
			TipoDocumento:   req.TipoDocumento,
			NumeroDocumento: req.NumeroDocumento,
			Nombres:         req.Nombres,
			Apellidos:       req.Apellidos,
			Telefono:        req.Telefono,
			Email:           req.Email,
			FechaNacimiento: fechaNac,
			Activo:          req.Activo,
		})
	})
}

func (s *Service) ToggleClientActive(ctx context.Context, authorID int64, authorRol string, id int64, activo bool) error {
	if authorRol != "ADMIN" && authorRol != "RECEPCION" {
		return httputil.Forbidden("No tiene permisos para cambiar estado de clientes")
	}

	return database.WithTxAndAudit(ctx, s.pool, authorID, func(tx pgx.Tx) error {
		qtx := s.db.WithTx(tx)
		return qtx.ToggleClientActive(ctx, sqlc.ToggleClientActiveParams{
			ID:     id,
			Activo: activo,
		})
	})
}

func (s *Service) UploadClientPhoto(ctx context.Context, authorID int64, authorRol string, clientID int64, file multipart.File, header *multipart.FileHeader) (string, error) {
	if authorRol != "ADMIN" && authorRol != "RECEPCION" {
		return "", httputil.Forbidden("No tiene permisos para subir foto de socios")
	}

	fotoURL, err := s.storage.SaveImage(file, header)
	if err != nil {
		return "", httputil.BadRequest(err.Error())
	}

	err = database.WithTxAndAudit(ctx, s.pool, authorID, func(tx pgx.Tx) error {
		qtx := s.db.WithTx(tx)
		return qtx.UpdateClientPhotoURL(ctx, sqlc.UpdateClientPhotoURLParams{
			ID:      clientID,
			FotoUrl: pgtype.Text{String: fotoURL, Valid: true},
		})
	})

	if err != nil {
		return "", err
	}

	return fotoURL, nil
}
