package clientes

type CreateClientRequest struct {
	TipoDocumento        string  `json:"tipo_documento" validate:"required,oneof=CC TI CE PASAPORTE PPT"`
	NumeroDocumento      string  `json:"numero_documento" validate:"required"`
	Nombres              string  `json:"nombres" validate:"required"`
	Apellidos            string  `json:"apellidos" validate:"required"`
	Telefono             string  `json:"telefono" validate:"required"`
	Email                string  `json:"email" validate:"required,email"`
	FechaNacimiento      *string `json:"fecha_nacimiento"`
	HabeasDataAceptado   bool    `json:"habeas_data_aceptado"`
	HabeasDataAceptadoEn *string `json:"habeas_data_aceptado_en"`
}

type UpdateClientRequest struct {
	TipoDocumento   string  `json:"tipo_documento" validate:"required,oneof=CC TI CE PASAPORTE PPT"`
	NumeroDocumento string  `json:"numero_documento" validate:"required"`
	Nombres         string  `json:"nombres" validate:"required"`
	Apellidos       string  `json:"apellidos" validate:"required"`
	Telefono        string  `json:"telefono" validate:"required"`
	Email           string  `json:"email" validate:"required,email"`
	FechaNacimiento *string `json:"fecha_nacimiento"`
	Activo          bool    `json:"activo"`
}

type ToggleClientStatusRequest struct {
	Activo bool `json:"activo"`
}
