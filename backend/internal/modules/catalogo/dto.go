package catalogo

type CreateDisciplinaRequest struct {
	Nombre         string  `json:"nombre" validate:"required"`
	Descripcion    *string `json:"descripcion"`
	HorarioGeneral *string `json:"horario_general"`
	Activo         *bool   `json:"activo"`
}

type UpdateDisciplinaRequest struct {
	Nombre         string  `json:"nombre" validate:"required"`
	Descripcion    *string `json:"descripcion"`
	HorarioGeneral *string `json:"horario_general"`
	Activo         bool    `json:"activo"`
}

type PlanDisciplinaItem struct {
	DisciplinaID      int64  `json:"disciplina_id" validate:"required"`
	DetalleFrecuencia string `json:"detalle_frecuencia" validate:"required"`
}

type CreatePlanRequest struct {
	Nombre            string               `json:"nombre" validate:"required"`
	Descripcion       *string              `json:"descripcion"`
	Modalidad         string               `json:"modalidad" validate:"required,oneof=PERIODO SESIONES PRUEBA"`
	MesesDuracion     *int32               `json:"meses_duracion"`
	DiasDuracion      *int32               `json:"dias_duracion"`
	CantidadSesiones  *int32               `json:"cantidad_sesiones"`
	PrecioActual      int64                `json:"precio_actual" validate:"min=0"`
	AplicaInscripcion bool                 `json:"aplica_inscripcion"`
	VisibleEnWeb      bool                 `json:"visible_en_web"`
	Activo            bool                 `json:"activo"`
	Disciplinas       []PlanDisciplinaItem `json:"disciplinas"`
}

type UpdatePlanRequest struct {
	Nombre            string               `json:"nombre" validate:"required"`
	Descripcion       *string              `json:"descripcion"`
	Modalidad         string               `json:"modalidad" validate:"required,oneof=PERIODO SESIONES PRUEBA"`
	MesesDuracion     *int32               `json:"meses_duracion"`
	DiasDuracion      *int32               `json:"dias_duracion"`
	CantidadSesiones  *int32               `json:"cantidad_sesiones"`
	PrecioActual      int64                `json:"precio_actual" validate:"min=0"`
	AplicaInscripcion bool                 `json:"aplica_inscripcion"`
	VisibleEnWeb      bool                 `json:"visible_en_web"`
	Activo            bool                 `json:"activo"`
	Disciplinas       []PlanDisciplinaItem `json:"disciplinas"`
}

type CreatePriceHistoryRequest struct {
	PrecioNuevo     int64  `json:"precio_nuevo" validate:"min=0"`
	FechaAplicacion string `json:"fecha_aplicacion" validate:"required"`
}
