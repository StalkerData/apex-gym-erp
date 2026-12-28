package seguridad

type LoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

type LoginResponse struct {
	User        UserDTO         `json:"user"`
	Permissions []PermissionDTO `json:"permissions"`
}

type UserDTO struct {
	ID        int64  `json:"id"`
	Email     string `json:"email"`
	RolCodigo string `json:"rol_codigo"`
	RolNombre string `json:"rol_nombre"`
}

type CreateUserRequest struct {
	RolID    int64  `json:"rol_id" validate:"required"`
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=6"`
	Activo   *bool  `json:"activo"`
}

type UpdateUserRequest struct {
	Activo   *bool   `json:"activo"`
	Password *string `json:"password" validate:"omitempty,min=6"`
}

type UpdateRolePermissionsRequest struct {
	PermisoIDs []int64 `json:"permiso_ids" validate:"required"`
}

type PaginatedUsersResponse struct {
	Data  []UserListDTO `json:"data"`
	Total int64         `json:"total"`
}

type UserListDTO struct {
	ID            int64   `json:"id"`
	RolID         int64   `json:"rol_id"`
	Email         string  `json:"email"`
	Activo        bool    `json:"activo"`
	UltimoLogin   *string `json:"ultimo_login"`
	FechaCreacion string  `json:"fecha_creacion"`
	RolCodigo     string  `json:"rol_codigo"`
	RolNombre     string  `json:"rol_nombre"`
}

type PaginatedAuditResponse struct {
	Data  []AuditLogDTO `json:"data"`
	Total int64         `json:"total"`
}

type AuditLogDTO struct {
	ID              int64       `json:"id"`
	UsuarioID       *int64      `json:"usuario_id"`
	UsuarioEmail    *string     `json:"usuario_email"`
	TablaAfectada   string      `json:"tabla_afectada"`
	RegistroID      int64       `json:"registro_id"`
	Accion          string      `json:"accion"`
	DatosAnteriores interface{} `json:"datos_anteriores"`
	DatosNuevos     interface{} `json:"datos_nuevos"`
	FechaHora       string      `json:"fecha_hora"`
}

type RoleDTO struct {
	ID          int64           `json:"id"`
	Codigo      string          `json:"codigo"`
	Nombre      string          `json:"nombre"`
	Descripcion *string         `json:"descripcion"`
	Permissions []PermissionDTO `json:"permissions,omitempty"`
}

type PermissionDTO struct {
	ID          int64   `json:"id"`
	Codigo      string  `json:"codigo"`
	Modulo      string  `json:"modulo"`
	Descripcion *string `json:"descripcion"`
}
