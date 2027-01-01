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
