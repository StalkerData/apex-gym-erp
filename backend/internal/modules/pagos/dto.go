package pagos

type AperturaCajaRequest struct {
	BaseInicialEfectivo int64 `json:"base_inicial_efectivo" validate:"min=0"`
}

type CierreCajaRequest struct {
	EfectivoContadoFisico int64   `json:"efectivo_contado_fisico" validate:"min=0"`
	Observaciones         *string `json:"observaciones"`
}

type ArqueoResponse struct {
	CajaTurnoID                  int64               `json:"caja_turno_id"`
	FechaApertura                string              `json:"fecha_apertura"`
	FechaCierre                  *string             `json:"fecha_cierre"`
	CajaEstado                   string              `json:"caja_estado"`
	BaseInicialEfectivo          int64               `json:"base_inicial_efectivo"`
	TotalEfectivoRecaudado       int64               `json:"total_efectivo_recaudado"`
	TotalTransferenciasRecaudado int64               `json:"total_transferencias_recaudado"`
	TotalRecaudadoTurno          int64               `json:"total_recaudado_turno"`
	TotalEfectivoEsperado        int64               `json:"total_efectivo_esperado"`
	TransferenciasDetalle        []TransferenciaItem `json:"transferencias_detalle"`
}

type TransferenciaItem struct {
	ID                    int64   `json:"id"`
	MontoTotal            int64   `json:"monto_total"`
	ReferenciaTransaccion *string `json:"referencia_transaccion"`
	FechaPago             string  `json:"fecha_pago"`
	MetodoPagoNombre      string  `json:"metodo_pago_nombre"`
	CajeroEmail           string  `json:"cajero_email"`
}

type MetodoPagoDTO struct {
	ID                 int64  `json:"id"`
	Codigo             string `json:"codigo"`
	Nombre             string `json:"nombre"`
	RequiereReferencia bool   `json:"requiere_referencia"`
	EsOnline           bool   `json:"es_online"`
	Activo             bool   `json:"activo"`
}

type CobroItemRequest struct {
	TipoItem       string `json:"tipo_item" validate:"required,oneof=SUSCRIPCION INSCRIPCION PRODUCTO"`
	ItemID         int64  `json:"item_id" validate:"required"`
	Cantidad       int32  `json:"cantidad" validate:"required,min=1"`
	PrecioUnitario *int64 `json:"precio_unitario"`
}

type CobroMostradorRequest struct {
	ClienteID             *int64             `json:"cliente_id"`
	MetodoPagoID          int64              `json:"metodo_pago_id" validate:"required"`
	ReferenciaTransaccion *string            `json:"referencia_transaccion"`
	Items                 []CobroItemRequest `json:"items" validate:"required,min=1,dive"`
}

type AnularPagoRequest struct {
	MotivoAnulacion string `json:"motivo_anulacion" validate:"required,min=3"`
}

type PagoDetalleDTO struct {
	ID                   int64   `json:"id"`
	PagoID               int64   `json:"pago_id"`
	SuscripcionID        *int64  `json:"suscripcion_id"`
	ProductoID           *int64  `json:"producto_id"`
	TipoItem             string  `json:"tipo_item"`
	DescripcionHistorica string  `json:"descripcion_historica"`
	Cantidad             int32   `json:"cantidad"`
	PrecioUnitario       int64   `json:"precio_unitario"`
	Subtotal             int64   `json:"subtotal"`
}

type PagoReciboDTO struct {
	ID                     int64            `json:"id"`
	ClienteID              *int64           `json:"cliente_id"`
	CajaTurnoID            *int64           `json:"caja_turno_id"`
	MetodoPagoID           int64            `json:"metodo_pago_id"`
	RegistradoPorUsuarioID int64            `json:"registrado_por_usuario_id"`
	AnuladoPorUsuarioID    *int64           `json:"anulado_por_usuario_id"`
	NumeroConsecutivo      string           `json:"numero_consecutivo"`
	ReferenciaTransaccion  *string          `json:"referencia_transaccion"`
	MontoTotal             int64            `json:"monto_total"`
	Estado                 string           `json:"estado"`
	MotivoAnulacion        *string          `json:"motivo_anulacion"`
	FechaPago              string           `json:"fecha_pago"`
	FechaAnulacion         *string          `json:"fecha_anulacion"`
	ClienteNombres         *string          `json:"cliente_nombres"`
	ClienteApellidos       *string          `json:"cliente_apellidos"`
	ClienteDocumento       *string          `json:"cliente_documento"`
	MetodoPagoNombre       string           `json:"metodo_pago_nombre"`
	RegistradoPorEmail     string           `json:"registrado_por_email"`
	AnuladoPorEmail        *string          `json:"anulado_por_email"`
	Detalles               []PagoDetalleDTO `json:"detalles"`
}
