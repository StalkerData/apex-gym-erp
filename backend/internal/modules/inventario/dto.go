package inventario

type CreateCategoriaActivoRequest struct {
	Nombre string `json:"nombre" validate:"required,max=100"`
	Activo *bool  `json:"activo"`
}

type CreateUbicacionGymRequest struct {
	Nombre      string  `json:"nombre" validate:"required,max=100"`
	Descripcion *string `json:"descripcion"`
	Activo      *bool   `json:"activo"`
}

type CreateActivoRequest struct {
	CategoriaActivoID int64   `json:"categoria_activo_id" validate:"required,min=1"`
	UbicacionID       int64   `json:"ubicacion_id" validate:"required,min=1"`
	CodigoInterno     *string `json:"codigo_interno" validate:"omitempty,max=50"`
	Nombre            string  `json:"nombre" validate:"required,max=120"`
	Descripcion       *string `json:"descripcion"`
	Cantidad          int     `json:"cantidad" validate:"min=0"`
}

type UpdateActivoRequest struct {
	CategoriaActivoID int64   `json:"categoria_activo_id" validate:"required,min=1"`
	UbicacionID       int64   `json:"ubicacion_id" validate:"required,min=1"`
	CodigoInterno     *string `json:"codigo_interno" validate:"omitempty,max=50"`
	Nombre            string  `json:"nombre" validate:"required,max=120"`
	Descripcion       *string `json:"descripcion"`
}

type CreateActivoNovedadRequest struct {
	TipoNovedad      string `json:"tipo_novedad" validate:"required,oneof=INGRESO_COMPRA MANTENIMIENTO SALIDA_DANO SALIDA_PERDIDA BAJA INVENTARIO_GENERAL"`
	CantidadAfectada int    `json:"cantidad_afectada" validate:"min=0"`
	Observacion      string `json:"observacion" validate:"required"`
}
