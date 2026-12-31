package suscripciones

type CreateSuscripcionRequest struct {
	ClienteID        int64  `json:"cliente_id" validate:"required"`
	PlanID           int64  `json:"plan_id" validate:"required"`
	MontoInscripcion *int64 `json:"monto_inscripcion"`
	FechaInicio      string `json:"fecha_inicio" validate:"required"`
}

type RenovarSuscripcionRequest struct {
	PlanID *int64 `json:"plan_id"`
}

type UpdateSuscripcionEstadoRequest struct {
	Estado string `json:"estado" validate:"required,oneof=PAUSADA CANCELADA ACTIVA"`
}
