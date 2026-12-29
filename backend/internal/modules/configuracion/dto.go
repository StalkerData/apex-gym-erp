package configuracion

type UpdateNegocioRequest struct {
	NombreComercial string  `json:"nombre_comercial" validate:"required"`
	Nit             string  `json:"nit" validate:"required"`
	Direccion       string  `json:"direccion" validate:"required"`
	Telefono        string  `json:"telefono" validate:"required"`
	EmailContacto   string  `json:"email_contacto" validate:"required,email"`
	TextoHabeasData string  `json:"texto_habeas_data" validate:"required"`
	TextoPieRecibo  *string `json:"texto_pie_recibo"`
}

type UpsertParametroRequest struct {
	AnioVigencia               int32   `json:"anio_vigencia" validate:"required,min=2024"`
	Smmlv                      int64   `json:"smmlv" validate:"required,min=1"`
	AuxilioTransporte          int64   `json:"auxilio_transporte" validate:"required,min=0"`
	HorasMaxSemanales          int32   `json:"horas_max_semanales" validate:"required,min=1,max=168"`
	PorcentajeSaludEmpleado    float64 `json:"porcentaje_salud_empleado" validate:"required,min=0,max=100"`
	PorcentajePensionEmpleado  float64 `json:"porcentaje_pension_empleado" validate:"required,min=0,max=100"`
	PorcentajeSaludEmpleador   float64 `json:"porcentaje_salud_empleador" validate:"required,min=0,max=100"`
	PorcentajePensionEmpleador float64 `json:"porcentaje_pension_empleador" validate:"required,min=0,max=100"`
	DiasAlertaPorVencer        int32   `json:"dias_alerta_por_vencer" validate:"required,min=0"`
	PrefijoRecibos             string  `json:"prefijo_recibos" validate:"required"`
	ValorInscripcionDefault    int64   `json:"valor_inscripcion_default" validate:"required,min=0"`
	Activo                     bool    `json:"activo"`
}
