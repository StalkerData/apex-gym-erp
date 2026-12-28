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

type PermissionDTO struct {
	Codigo string `json:"codigo"`
	Modulo string `json:"modulo"`
}
