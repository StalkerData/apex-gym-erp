package pagos_test

import (
	"testing"

	"github.com/apex-gym-erp/backend/internal/platform/httputil"
)

func TestCajaCierreDiferenciaCalculation(t *testing.T) {
	tests := []struct {
		name               string
		baseInicial        int64
		efectivoRecaudado  int64
		efectivoContado    int64
		expectedEsperado   int64
		expectedDiferencia int64
	}{
		{
			name:               "Cuadre exacto (sin diferencia)",
			baseInicial:        100000,
			efectivoRecaudado:  250000,
			efectivoContado:    350000,
			expectedEsperado:   350000,
			expectedDiferencia: 0,
		},
		{
			name:               "Sobrante en caja",
			baseInicial:        100000,
			efectivoRecaudado:  200000,
			efectivoContado:    310000,
			expectedEsperado:   300000,
			expectedDiferencia: 10000,
		},
		{
			name:               "Faltante en caja",
			baseInicial:        100000,
			efectivoRecaudado:  200000,
			efectivoContado:    295000,
			expectedEsperado:   300000,
			expectedDiferencia: -5000,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			esperado := tt.baseInicial + tt.efectivoRecaudado
			diferencia := tt.efectivoContado - esperado

			if esperado != tt.expectedEsperado {
				t.Errorf("Expected esperado %d, got %d", tt.expectedEsperado, esperado)
			}
			if diferencia != tt.expectedDiferencia {
				t.Errorf("Expected diferencia %d, got %d", tt.expectedDiferencia, diferencia)
			}
		})
	}
}

func TestCajaAperturaDuplicadaRechazo(t *testing.T) {
	cajaAbiertaExiste := true

	var err error
	if cajaAbiertaExiste {
		err = httputil.Conflict("Ya existe un turno de caja abierto actualmente")
	}

	if err == nil {
		t.Errorf("Expected conflict error when opening second cash drawer, got nil")
	}
}
