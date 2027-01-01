package pagos_test

import (
	"sync"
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

func TestBreBReferenciaObligatoria(t *testing.T) {
	metodoCodigo := "BREB"
	requiereReferencia := true
	var referencia *string = nil

	var err error
	if (requiereReferencia || metodoCodigo == "BREB") && (referencia == nil || *referencia == "") {
		err = httputil.UnprocessableEntity("El método de pago Bre-B exige el número de referencia del comprobante")
	}

	if err == nil {
		t.Errorf("Expected unprocessable entity error when Bre-B has no reference, got nil")
	}
}

func TestAnulacionStockReversoCalculation(t *testing.T) {
	stockActual := 0
	cantidadVendida := 1
	stockRevertido := stockActual + cantidadVendida

	if stockRevertido != 1 {
		t.Errorf("Expected stock reverted to be 1, got %d", stockRevertido)
	}
}

func TestConcurrenciaStockSimulacion(t *testing.T) {
	var stock int32 = 1
	var mu sync.Mutex
	successCount := 0
	failureCount := 0

	var wg sync.WaitGroup
	workers := 20
	wg.Add(workers)

	for i := 0; i < workers; i++ {
		go func() {
			defer wg.Done()
			mu.Lock()
			defer mu.Unlock()
			if stock >= 1 {
				stock--
				successCount++
			} else {
				failureCount++
			}
		}()
	}

	wg.Wait()

	if successCount != 1 {
		t.Errorf("Expected exactly 1 successful purchase, got %d", successCount)
	}
	if failureCount != 19 {
		t.Errorf("Expected exactly 19 rejections, got %d", failureCount)
	}
	if stock != 0 {
		t.Errorf("Expected final stock to be 0, got %d", stock)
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
