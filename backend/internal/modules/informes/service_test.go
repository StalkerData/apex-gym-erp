package informes_test

import (
	"encoding/json"
	"testing"

	"github.com/apex-gym-erp/backend/internal/modules/informes"
)

func TestDashboardRolePayloadSecurity(t *testing.T) {
	entrenadorDTO := informes.EntrenadorDashboardDTO{
		TrabajadorID: 1,
		Nombres:      "Roberto",
		Apellidos:    "Sánchez",
		HorasMes:     40.0,
	}

	socioDTO := informes.SocioDashboardDTO{
		ClienteID:         1,
		Nombres:           "Carlos",
		Apellidos:         "Pérez",
		SuscripcionEstado: nil,
	}

	entrenadorJSON, _ := json.Marshal(entrenadorDTO)
	socioJSON, _ := json.Marshal(socioDTO)

	var entrenadorMap map[string]interface{}
	var socioMap map[string]interface{}

	_ = json.Unmarshal(entrenadorJSON, &entrenadorMap)
	_ = json.Unmarshal(socioJSON, &socioMap)

	forbiddenKeys := []string{"total_ingresos_mes", "total_egresos_mes", "utilidad_neta_mes", "nomina_pendiente"}

	for _, key := range forbiddenKeys {
		if _, exists := entrenadorMap[key]; exists {
			t.Errorf("Security breach: Entrenador payload contains forbidden key: %s", key)
		}
		if _, exists := socioMap[key]; exists {
			t.Errorf("Security breach: Socio payload contains forbidden key: %s", key)
		}
	}
}
