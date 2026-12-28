package seguridad

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/apex-gym-erp/backend/internal/platform/auth"
	"github.com/apex-gym-erp/backend/internal/platform/database"
	"github.com/apex-gym-erp/backend/internal/platform/database/sqlc"
	"github.com/apex-gym-erp/backend/internal/platform/httputil"
)

type Service struct {
	db        *sqlc.Queries
	pool      *pgxpool.Pool
	jwtSecret string
}

func NewService(db *sqlc.Queries, pool *pgxpool.Pool, jwtSecret string) *Service {
	return &Service{db: db, pool: pool, jwtSecret: jwtSecret}
}

func ValidateRoleHierarchy(authorRol string, targetRolID int64) error {
	if authorRol == "RECEPCION" {
		if targetRolID != 3 && targetRolID != 5 {
			return httputil.Forbidden("El rol de recepción solo puede crear usuarios Entrenador o Socio")
		}
	} else if authorRol != "ADMIN" {
		return httputil.Forbidden("No tiene permisos para crear usuarios")
	}
	return nil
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

func (s *Service) ListUsers(ctx context.Context, search string, rolID int64, activo *bool, limit, offset int32) (PaginatedUsersResponse, error) {
	var nSearch pgtype.Text
	if search != "" {
		nSearch = pgtype.Text{String: search, Valid: true}
	}

	var nRolID pgtype.Int8
	if rolID > 0 {
		nRolID = pgtype.Int8{Int64: rolID, Valid: true}
	}

	var nActivo pgtype.Bool
	if activo != nil {
		nActivo = pgtype.Bool{Bool: *activo, Valid: true}
	}

	users, err := s.db.ListUsers(ctx, sqlc.ListUsersParams{
		Limit:  limit,
		Offset: offset,
		Search: nSearch,
		RolID:  nRolID,
		Activo: nActivo,
	})
	if err != nil {
		return PaginatedUsersResponse{}, httputil.Internal(err)
	}

	total, err := s.db.CountUsers(ctx, sqlc.CountUsersParams{
		Search: nSearch,
		RolID:  nRolID,
		Activo: nActivo,
	})
	if err != nil {
		return PaginatedUsersResponse{}, httputil.Internal(err)
	}

	list := make([]UserListDTO, len(users))
	for i, u := range users {
		var lastLogin *string
		if u.UltimoLogin.Valid {
			formatted := u.UltimoLogin.Time.Format(time.RFC3339)
			lastLogin = &formatted
		}
		list[i] = UserListDTO{
			ID:            u.ID,
			RolID:         u.RolID,
			Email:         u.Email,
			Activo:        u.Activo,
			UltimoLogin:   lastLogin,
			FechaCreacion: u.FechaCreacion.Format(time.RFC3339),
			RolCodigo:     u.RolCodigo,
			RolNombre:     u.RolNombre,
		}
	}

	return PaginatedUsersResponse{Data: list, Total: total}, nil
}

func (s *Service) CreateUser(ctx context.Context, authorID int64, authorRol string, req CreateUserRequest) (UserListDTO, error) {
	if err := ValidateRoleHierarchy(authorRol, req.RolID); err != nil {
		return UserListDTO{}, err
	}

	hashedPwd, err := auth.HashPassword(req.Password)
	if err != nil {
		return UserListDTO{}, httputil.Internal(err)
	}

	activo := true
	if req.Activo != nil {
		activo = *req.Activo
	}

	var nCreador pgtype.Int8
	if authorID > 0 {
		nCreador = pgtype.Int8{Int64: authorID, Valid: true}
	}

	var createdUser sqlc.CreateUserRow
	err = database.WithTxAndAudit(ctx, s.pool, authorID, func(tx pgx.Tx) error {
		qtx := s.db.WithTx(tx)
		u, txErr := qtx.CreateUser(ctx, sqlc.CreateUserParams{
			RolID:              req.RolID,
			CreadoPorUsuarioID: nCreador,
			Email:              req.Email,
			PasswordHash:       hashedPwd,
			Activo:             activo,
		})
		if txErr != nil {
			return httputil.Conflict("El correo electrónico ya está registrado o datos inválidos")
		}
		createdUser = u
		return nil
	})

	if err != nil {
		return UserListDTO{}, err
	}

	fullUser, err := s.db.GetUserByID(ctx, createdUser.ID)
	if err != nil {
		return UserListDTO{
			ID:            createdUser.ID,
			RolID:         createdUser.RolID,
			Email:         createdUser.Email,
			Activo:        createdUser.Activo,
			FechaCreacion: createdUser.FechaCreacion.Format(time.RFC3339),
		}, nil
	}

	return UserListDTO{
		ID:            fullUser.ID,
		RolID:         fullUser.RolID,
		Email:         fullUser.Email,
		Activo:        fullUser.Activo,
		FechaCreacion: fullUser.FechaCreacion.Format(time.RFC3339),
		RolCodigo:     fullUser.RolCodigo,
		RolNombre:     fullUser.RolNombre,
	}, nil
}

func (s *Service) UpdateUser(ctx context.Context, authorID int64, authorRol string, targetUserID int64, req UpdateUserRequest) error {
	if authorRol != "ADMIN" && authorRol != "RECEPCION" {
		return httputil.Forbidden("No tiene permisos para modificar usuarios")
	}

	return database.WithTxAndAudit(ctx, s.pool, authorID, func(tx pgx.Tx) error {
		qtx := s.db.WithTx(tx)

		if req.Activo != nil {
			if err := qtx.UpdateUserStatus(ctx, sqlc.UpdateUserStatusParams{
				ID:     targetUserID,
				Activo: *req.Activo,
			}); err != nil {
				return httputil.Internal(err)
			}
		}

		if req.Password != nil && *req.Password != "" {
			hashedPwd, err := auth.HashPassword(*req.Password)
			if err != nil {
				return httputil.Internal(err)
			}
			if err := qtx.UpdateUserPassword(ctx, sqlc.UpdateUserPasswordParams{
				ID:           targetUserID,
				PasswordHash: hashedPwd,
			}); err != nil {
				return httputil.Internal(err)
			}
		}

		return nil
	})
}

func (s *Service) ListRoles(ctx context.Context) ([]RoleDTO, error) {
	roles, err := s.db.ListRoles(ctx)
	if err != nil {
		return nil, httputil.Internal(err)
	}

	result := make([]RoleDTO, len(roles))
	for i, r := range roles {
		desc := r.Descripcion.String
		perms, _ := s.db.GetRolePermissions(ctx, r.ID)
		permList := make([]PermissionDTO, len(perms))
		for j, p := range perms {
			pDesc := p.Descripcion.String
			permList[j] = PermissionDTO{
				ID:          p.ID,
				Codigo:      p.Codigo,
				Modulo:      p.Modulo,
				Descripcion: &pDesc,
			}
		}

		result[i] = RoleDTO{
			ID:          r.ID,
			Codigo:      r.Codigo,
			Nombre:      r.Nombre,
			Descripcion: &desc,
			Permissions: permList,
		}
	}

	return result, nil
}

func (s *Service) UpdateRolePermissions(ctx context.Context, authorID int64, authorRol string, rolID int64, req UpdateRolePermissionsRequest) error {
	if authorRol != "ADMIN" {
		return httputil.Forbidden("Solo el Administrador puede modificar los permisos de los roles")
	}

	return database.WithTxAndAudit(ctx, s.pool, authorID, func(tx pgx.Tx) error {
		qtx := s.db.WithTx(tx)

		if err := qtx.DeleteRolePermissions(ctx, rolID); err != nil {
			return httputil.Internal(err)
		}

		for _, permisoID := range req.PermisoIDs {
			if err := qtx.InsertRolePermission(ctx, sqlc.InsertRolePermissionParams{
				RolID:     rolID,
				PermisoID: permisoID,
			}); err != nil {
				return httputil.Internal(err)
			}
		}

		return nil
	})
}

func (s *Service) ListAuditLogs(ctx context.Context, authorRol string, tabla string, usuarioID int64, fechaInicio, fechaFin *time.Time, limit, offset int32) (PaginatedAuditResponse, error) {
	if authorRol != "ADMIN" {
		return PaginatedAuditResponse{}, httputil.Forbidden("Solo el Administrador puede consultar la auditoría del sistema")
	}

	var nTabla pgtype.Text
	if tabla != "" {
		nTabla = pgtype.Text{String: tabla, Valid: true}
	}

	var nUsuarioID pgtype.Int8
	if usuarioID > 0 {
		nUsuarioID = pgtype.Int8{Int64: usuarioID, Valid: true}
	}

	var nFechaInicio, nFechaFin pgtype.Timestamptz
	if fechaInicio != nil {
		nFechaInicio = pgtype.Timestamptz{Time: *fechaInicio, Valid: true}
	}
	if fechaFin != nil {
		nFechaFin = pgtype.Timestamptz{Time: *fechaFin, Valid: true}
	}

	logs, err := s.db.ListAuditLogs(ctx, sqlc.ListAuditLogsParams{
		Limit:         limit,
		Offset:        offset,
		TablaAfectada: nTabla,
		UsuarioID:     nUsuarioID,
		FechaInicio:   nFechaInicio,
		FechaFin:      nFechaFin,
	})
	if err != nil {
		return PaginatedAuditResponse{}, httputil.Internal(err)
	}

	total, err := s.db.CountAuditLogs(ctx, sqlc.CountAuditLogsParams{
		TablaAfectada: nTabla,
		UsuarioID:     nUsuarioID,
		FechaInicio:   nFechaInicio,
		FechaFin:      nFechaFin,
	})
	if err != nil {
		return PaginatedAuditResponse{}, httputil.Internal(err)
	}

	list := make([]AuditLogDTO, len(logs))
	for i, l := range logs {
		var uID *int64
		if l.UsuarioID.Valid {
			id := l.UsuarioID.Int64
			uID = &id
		}
		var uEmail *string
		if l.UsuarioEmail.Valid {
			email := l.UsuarioEmail.String
			uEmail = &email
		}

		var prev interface{}
		if l.DatosAnteriores != nil {
			prev = l.DatosAnteriores
		}
		var next interface{}
		if l.DatosNuevos != nil {
			next = l.DatosNuevos
		}

		list[i] = AuditLogDTO{
			ID:              l.ID,
			UsuarioID:       uID,
			UsuarioEmail:    uEmail,
			TablaAfectada:   l.TablaAfectada,
			RegistroID:      l.RegistroID,
			Accion:          l.Accion,
			DatosAnteriores: prev,
			DatosNuevos:     next,
			FechaHora:       l.FechaHora.Format(time.RFC3339),
		}
	}

	return PaginatedAuditResponse{Data: list, Total: total}, nil
}
