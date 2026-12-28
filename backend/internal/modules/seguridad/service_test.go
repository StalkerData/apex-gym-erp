package seguridad_test

import (
	"testing"

	"github.com/apex-gym-erp/backend/internal/modules/seguridad"
	"github.com/apex-gym-erp/backend/internal/platform/httputil"
)

func TestRoleHierarchyValidation(t *testing.T) {
	tests := []struct {
		name      string
		authorRol string
		targetRol int64
		wantErr   bool
	}{
		{
			name:      "Admin can create Admin (rol_id=1)",
			authorRol: "ADMIN",
			targetRol: 1,
			wantErr:   false,
		},
		{
			name:      "Admin can create Entrenador (rol_id=3)",
			authorRol: "ADMIN",
			targetRol: 3,
			wantErr:   false,
		},
		{
			name:      "Recepcion can create Entrenador (rol_id=3)",
			authorRol: "RECEPCION",
			targetRol: 3,
			wantErr:   false,
		},
		{
			name:      "Recepcion can create Socio (rol_id=5)",
			authorRol: "RECEPCION",
			targetRol: 5,
			wantErr:   false,
		},
		{
			name:      "Recepcion CANNOT create Admin (rol_id=1)",
			authorRol: "RECEPCION",
			targetRol: 1,
			wantErr:   true,
		},
		{
			name:      "Recepcion CANNOT create Contador (rol_id=4)",
			authorRol: "RECEPCION",
			targetRol: 4,
			wantErr:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := seguridad.ValidateRoleHierarchy(tt.authorRol, tt.targetRol)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateRoleHierarchy() error = %v, wantErr %v", err, tt.wantErr)
			} else if err != nil && tt.wantErr {
				if httputil.HTTPStatus(err) != 403 {
					t.Errorf("expected HTTP 403, got status %d", httputil.HTTPStatus(err))
				}
			}
		})
	}
}
