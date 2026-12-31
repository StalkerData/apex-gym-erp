package catalogo_test

import (
	"testing"

	"github.com/apex-gym-erp/backend/internal/modules/catalogo"
)

func TestValidatePlanModalidadPrueba(t *testing.T) {
	dias := int32(7)

	validReq := catalogo.CreatePlanRequest{
		Modalidad:         "PRUEBA",
		DiasDuracion:      &dias,
		PrecioActual:      0,
		AplicaInscripcion: false,
	}
	if err := catalogo.ValidatePlanModalidad(validReq); err != nil {
		t.Errorf("Expected valid PRUEBA plan to pass, got error: %v", err)
	}

	invalidPriceReq := catalogo.CreatePlanRequest{
		Modalidad:         "PRUEBA",
		DiasDuracion:      &dias,
		PrecioActual:      10000,
		AplicaInscripcion: false,
	}
	if err := catalogo.ValidatePlanModalidad(invalidPriceReq); err == nil {
		t.Errorf("Expected PRUEBA plan with price > 0 to fail validation")
	}

	invalidInscReq := catalogo.CreatePlanRequest{
		Modalidad:         "PRUEBA",
		DiasDuracion:      &dias,
		PrecioActual:      0,
		AplicaInscripcion: true,
	}
	if err := catalogo.ValidatePlanModalidad(invalidInscReq); err == nil {
		t.Errorf("Expected PRUEBA plan with aplica_inscripcion=true to fail validation")
	}
}
