package informes

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/apex-gym-erp/backend/internal/platform/database/sqlc"
	"github.com/apex-gym-erp/backend/internal/platform/httputil"
)

type Service struct {
	db *sqlc.Queries
}

func NewService(db *sqlc.Queries) *Service {
	return &Service{db: db}
}

func (s *Service) GetResumen(ctx context.Context, userID int64, rolCodigo string) (DashboardResponse, error) {
	switch rolCodigo {
	case "ADMIN", "RECEPCION":
		metrics, err := s.db.GetAdminDashboardMetrics(ctx)
		if err != nil {
			return DashboardResponse{}, httputil.Internal(err)
		}

		caja, err := s.db.GetTodayCajaStatus(ctx)
		var cajaAbierta bool = false
		var turnoID *int64
		var baseEf int64 = 0
		if err == nil {
			cajaAbierta = true
			tID := caja.ID
			turnoID = &tID
			baseEf = caja.BaseInicialEfectivo
		}

		balance, err := s.db.GetCurrentMonthBalance(ctx)
		var ingresos, egresos int64 = 0, 0
		if err == nil {
			ingresos = balance.TotalIngresos
			egresos = balance.TotalEgresos
		}

		data := AdminDashboardDTO{
			TotalSociosActivos:        metrics.TotalSociosActivos,
			TotalSuscripcionesActivas: metrics.TotalSuscripcionesActivas,
			SociosPorVencer:           metrics.SociosPorVencer,
			ProductosStockCritico:     metrics.ProductosStockCritico,
			CajaAbierta:               cajaAbierta,
			CajaTurnoID:               turnoID,
			BaseInicialEfectivo:       baseEf,
			TotalIngresosMes:          ingresos,
			TotalEgresosMes:           egresos,
			UtilidadNetaMes:           ingresos - egresos,
		}
		return DashboardResponse{Role: rolCodigo, Data: data}, nil

	case "CONTADOR":
		metrics, err := s.db.GetContadorDashboardMetrics(ctx)
		if err != nil {
			return DashboardResponse{}, httputil.Internal(err)
		}
		data := ContadorDashboardDTO{
			TotalIngresosMes: metrics.TotalIngresos,
			TotalEgresosMes:  metrics.TotalEgresos,
			UtilidadNetaMes:  metrics.TotalIngresos - metrics.TotalEgresos,
			NominaPendiente:  metrics.NominaPendiente,
		}
		return DashboardResponse{Role: rolCodigo, Data: data}, nil

	case "ENTRENADOR":
		nUserID := pgtype.Int8{Int64: userID, Valid: true}
		metrics, err := s.db.GetEntrenadorDashboardMetrics(ctx, nUserID)
		if err != nil {
			return DashboardResponse{Role: rolCodigo, Data: EntrenadorDashboardDTO{}}, nil
		}
		var estadoNomina *string
		if metrics.UltimaNominaEstado != "" {
			est := metrics.UltimaNominaEstado
			estadoNomina = &est
		}

		data := EntrenadorDashboardDTO{
			TrabajadorID:       metrics.TrabajadorID,
			Nombres:            metrics.Nombres,
			Apellidos:          metrics.Apellidos,
			HorasMes:           metrics.HorasMes,
			UltimaNominaEstado: estadoNomina,
		}
		return DashboardResponse{Role: rolCodigo, Data: data}, nil

	case "SOCIO":
		nUserID := pgtype.Int8{Int64: userID, Valid: true}
		metrics, err := s.db.GetSocioDashboardMetrics(ctx, nUserID)
		if err != nil {
			return DashboardResponse{Role: rolCodigo, Data: SocioDashboardDTO{}}, nil
		}
		var subID *int64
		var sesiones, diasRest *int32
		var planNom, subEst, fechaFin *string

		if metrics.SuscripcionID != 0 {
			id := metrics.SuscripcionID
			subID = &id
		}
		if metrics.PlanNombre.Valid {
			pn := metrics.PlanNombre.String
			planNom = &pn
		}
		if metrics.SuscripcionEstado != "" {
			se := metrics.SuscripcionEstado
			subEst = &se
		}
		if metrics.FechaFin.Valid {
			ff := metrics.FechaFin.Time.Format("2006-01-02")
			fechaFin = &ff
		}
		if metrics.SesionesRestantes.Valid {
			sr := metrics.SesionesRestantes.Int32
			sesiones = &sr
		}
		if metrics.DiasRestantes != 0 {
			dr := metrics.DiasRestantes
			diasRest = &dr
		}

		data := SocioDashboardDTO{
			ClienteID:         metrics.ClienteID,
			Nombres:           metrics.Nombres,
			Apellidos:         metrics.Apellidos,
			SuscripcionID:     subID,
			PlanNombre:        planNom,
			SuscripcionEstado: subEst,
			FechaFin:          fechaFin,
			SesionesRestantes: sesiones,
			DiasRestantes:     diasRest,
		}
		return DashboardResponse{Role: rolCodigo, Data: data}, nil

	default:
		return DashboardResponse{}, httputil.Forbidden("Rol no autorizado para dashboard")
	}
}
