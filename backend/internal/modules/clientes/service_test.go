package clientes_test

import (
	"context"
	"testing"

	"github.com/apex-gym-erp/backend/internal/modules/clientes"
	"github.com/apex-gym-erp/backend/internal/platform/httputil"
)

func TestHabeasDataValidation(t *testing.T) {
	s := clientes.NewService(nil, nil, nil)

	req := clientes.CreateClientRequest{
		TipoDocumento:      "CC",
		NumeroDocumento:    "12345678",
		Nombres:            "Juan",
		Apellidos:          "Pérez",
		Telefono:           "3001234567",
		Email:              "juan@example.com",
		HabeasDataAceptado: false,
	}

	_, err := s.CreateClient(context.Background(), 1, "ADMIN", req)
	if err == nil {
		t.Errorf("Expected error when Habeas Data is not accepted, got nil")
	} else if httputil.HTTPStatus(err) != 400 {
		t.Errorf("Expected HTTP 400 for missing Habeas Data, got %d", httputil.HTTPStatus(err))
	}
}
