package seguridad

import (
	"context"
	"time"

	"github.com/apex-gym-erp/backend/internal/platform/auth"
	"github.com/apex-gym-erp/backend/internal/platform/database/sqlc"
	"github.com/apex-gym-erp/backend/internal/platform/httputil"
)

type Service struct {
	db        *sqlc.Queries
	jwtSecret string
}

func NewService(db *sqlc.Queries, jwtSecret string) *Service {
	return &Service{db: db, jwtSecret: jwtSecret}
}

func (s *Service) Login(ctx context.Context, email, password string) (string, LoginResponse, error) {
	user, err := s.db.GetUserByEmail(ctx, email)
	if err != nil {
		return "", LoginResponse{}, httputil.Unauthorized("Credenciales inválidas")
	}

	match, err := auth.CheckPasswordHash(password, user.PasswordHash)
	if err != nil || !match {
		return "", LoginResponse{}, httputil.Unauthorized("Credenciales inválidas")
	}

	if !user.Activo {
		return "", LoginResponse{}, httputil.Forbidden("Usuario inactivo")
	}

	perms, err := s.db.GetPermissionsByRolID(ctx, user.RolID)
	if err != nil {
		return "", LoginResponse{}, httputil.Internal(err)
	}

	token, err := auth.GenerateToken(user.ID, user.Email, user.RolCodigo, s.jwtSecret, 24*time.Hour)
	if err != nil {
		return "", LoginResponse{}, httputil.Internal(err)
	}

	_ = s.db.UpdateUserLastLogin(ctx, user.ID)

	permList := make([]PermissionDTO, len(perms))
	for i, p := range perms {
		permList[i] = PermissionDTO{
			Codigo: p.Codigo,
			Modulo: p.Modulo,
		}
	}

	resp := LoginResponse{
		User: UserDTO{
			ID:        user.ID,
			Email:     user.Email,
			RolCodigo: user.RolCodigo,
			RolNombre: user.RolNombre,
		},
		Permissions: permList,
	}

	return token, resp, nil
}

func (s *Service) GetMe(ctx context.Context, userID int64) (LoginResponse, error) {
	user, err := s.db.GetUserByID(ctx, userID)
	if err != nil {
		return LoginResponse{}, httputil.Unauthorized("Usuario no encontrado o inactivo")
	}

	perms, err := s.db.GetPermissionsByRolID(ctx, user.RolID)
	if err != nil {
		return LoginResponse{}, httputil.Internal(err)
	}

	permList := make([]PermissionDTO, len(perms))
	for i, p := range perms {
		permList[i] = PermissionDTO{
			Codigo: p.Codigo,
			Modulo: p.Modulo,
		}
	}

	resp := LoginResponse{
		User: UserDTO{
			ID:        user.ID,
			Email:     user.Email,
			RolCodigo: user.RolCodigo,
			RolNombre: user.RolNombre,
		},
		Permissions: permList,
	}

	return resp, nil
}
