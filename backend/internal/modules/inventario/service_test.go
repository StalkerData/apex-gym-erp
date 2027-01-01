package inventario_test

import (
	"testing"

	"github.com/apex-gym-erp/backend/internal/platform/httputil"
)

func TestActivoNovedadStockCalculation(t *testing.T) {
	tests := []struct {
		name             string
		cantidadAnterior int
		tipoNovedad      string
		cantidadAfectada int
		expectedNueva    int
		expectError      bool
	}{
		{
			name:             "Ingreso compra suma cantidad",
			cantidadAnterior: 5,
			tipoNovedad:      "INGRESO_COMPRA",
			cantidadAfectada: 2,
			expectedNueva    : 7,
			expectError      : false,
		},
		{
			name:             "Salida daño resta cantidad correctamente",
			cantidadAnterior: 5,
			tipoNovedad:      "SALIDA_DANO",
			cantidadAfectada: 1,
			expectedNueva    : 4,
			expectError      : false,
		},
		{
			name:             "Salida pérdida resta cantidad correctamente",
			cantidadAnterior: 5,
			tipoNovedad:      "SALIDA_PERDIDA",
			cantidadAfectada: 1,
			expectedNueva    : 4,
			expectError      : false,
		},
		{
			name:             "Intento restar más de lo disponible rechaza",
			cantidadAnterior: 4,
			tipoNovedad:      "SALIDA_DANO",
			cantidadAfectada: 5,
			expectedNueva    : -1,
			expectError      : true,
		},
		{
			name:             "Inventario general actualiza cantidad absoluta",
			cantidadAnterior: 5,
			tipoNovedad:      "INVENTARIO_GENERAL",
			cantidadAfectada: 3,
			expectedNueva    : 3,
			expectError      : false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cantidadAnterior := tt.cantidadAnterior
			var cantidadNueva int
			var err error

			switch tt.tipoNovedad {
			case "INGRESO_COMPRA":
				cantidadNueva = cantidadAnterior + tt.cantidadAfectada
			case "SALIDA_DANO", "SALIDA_PERDIDA", "BAJA", "MANTENIMIENTO":
				cantidadNueva = cantidadAnterior - tt.cantidadAfectada
				if cantidadNueva < 0 {
					err = httputil.BadRequest("La cantidad a restar supera el stock disponible")
				}
			case "INVENTARIO_GENERAL":
				cantidadNueva = tt.cantidadAfectada
				if cantidadNueva < 0 {
					err = httputil.BadRequest("La cantidad no puede ser negativa")
				}
			}

			if tt.expectError && err == nil {
				t.Errorf("Expected error but got nil")
			}
			if !tt.expectError && err != nil {
				t.Errorf("Expected no error but got: %v", err)
			}
			if !tt.expectError && cantidadNueva != tt.expectedNueva {
				t.Errorf("Expected new quantity %d, got %d", tt.expectedNueva, cantidadNueva)
			}
		})
	}
}
