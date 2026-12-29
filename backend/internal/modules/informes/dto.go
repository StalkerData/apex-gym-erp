package informes

type DashboardResponse struct {
	Role string      `json:"role"`
	Data interface{} `json:"data"`
}

type AdminDashboardDTO struct {
	TotalSociosActivos        int64  `json:"total_socios_activos"`
	TotalSuscripcionesActivas int64  `json:"total_suscripciones_activas"`
	SociosPorVencer           int64  `json:"socios_por_vencer"`
	ProductosStockCritico     int64  `json:"productos_stock_critico"`
	CajaAbierta               bool   `json:"caja_abierta"`
	CajaTurnoID               *int64 `json:"caja_turno_id,omitempty"`
	BaseInicialEfectivo       int64  `json:"base_inicial_efectivo"`
	TotalIngresosMes          int64  `json:"total_ingresos_mes"`
	TotalEgresosMes           int64  `json:"total_egresos_mes"`
	UtilidadNetaMes           int64  `json:"utilidad_neta_mes"`
}

type ContadorDashboardDTO struct {
	TotalIngresosMes int64 `json:"total_ingresos_mes"`
	TotalEgresosMes  int64 `json:"total_egresos_mes"`
	UtilidadNetaMes  int64 `json:"utilidad_neta_mes"`
	NominaPendiente  int64 `json:"nomina_pendiente"`
}

type EntrenadorDashboardDTO struct {
	TrabajadorID       int64   `json:"trabajador_id"`
	Nombres            string  `json:"nombres"`
	Apellidos          string  `json:"apellidos"`
	HorasMes           float64 `json:"horas_mes"`
	UltimaNominaEstado *string `json:"ultima_nomina_estado,omitempty"`
}

type SocioDashboardDTO struct {
	ClienteID         int64   `json:"cliente_id"`
	Nombres           string  `json:"nombres"`
	Apellidos         string  `json:"apellidos"`
	SuscripcionID     *int64  `json:"suscripcion_id,omitempty"`
	PlanNombre        *string `json:"plan_nombre,omitempty"`
	SuscripcionEstado *string `json:"suscripcion_estado,omitempty"`
	FechaFin          *string `json:"fecha_fin,omitempty"`
	SesionesRestantes *int32  `json:"sesiones_restantes,omitempty"`
	DiasRestantes     *int32  `json:"dias_restantes,omitempty"`
}
