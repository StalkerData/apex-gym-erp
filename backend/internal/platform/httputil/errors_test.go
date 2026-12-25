package httputil_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/apex-gym-erp/backend/internal/platform/httputil"
)

func TestAppErrorsHTTPStatusMapping(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		err        error
		wantStatus int
		wantCode   string
		wantMsg    string
	}{
		{
			name:       "400 BadRequest",
			err:        httputil.BadRequest("Parámetros inválidos"),
			wantStatus: http.StatusBadRequest,
			wantCode:   "BAD_REQUEST",
			wantMsg:    "Parámetros inválidos",
		},
		{
			name:       "401 Unauthorized",
			err:        httputil.Unauthorized("Sesión no iniciada"),
			wantStatus: http.StatusUnauthorized,
			wantCode:   "UNAUTHORIZED",
			wantMsg:    "Sesión no iniciada",
		},
		{
			name:       "403 Forbidden",
			err:        httputil.Forbidden("Permisos insuficientes"),
			wantStatus: http.StatusForbidden,
			wantCode:   "FORBIDDEN",
			wantMsg:    "Permisos insuficientes",
		},
		{
			name:       "404 NotFound",
			err:        httputil.NotFound("Recurso no encontrado"),
			wantStatus: http.StatusNotFound,
			wantCode:   "NOT_FOUND",
			wantMsg:    "Recurso no encontrado",
		},
		{
			name:       "409 Conflict",
			err:        httputil.Conflict("Documento duplicado"),
			wantStatus: http.StatusConflict,
			wantCode:   "CONFLICT",
			wantMsg:    "Documento duplicado",
		},
		{
			name:       "422 UnprocessableEntity",
			err:        httputil.UnprocessableEntity("Error de validación", map[string]string{"email": "inválido"}),
			wantStatus: http.StatusUnprocessableEntity,
			wantCode:   "UNPROCESSABLE_ENTITY",
			wantMsg:    "Error de validación",
		},
		{
			name:       "500 Internal error oculta detalle técnico",
			err:        httputil.Internal(errors.New("pq: connection refused")),
			wantStatus: http.StatusInternalServerError,
			wantCode:   "INTERNAL_ERROR",
			wantMsg:    "Error interno del servidor",
		},
		{
			name:       "500 Error genérico no tipado",
			err:        errors.New("fallo inesperado"),
			wantStatus: http.StatusInternalServerError,
			wantCode:   "INTERNAL_ERROR",
			wantMsg:    "Error interno del servidor",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			gotStatus := httputil.HTTPStatus(tc.err)
			if gotStatus != tc.wantStatus {
				t.Fatalf("HTTPStatus() = %d, quiero %d", gotStatus, tc.wantStatus)
			}

			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, "/api/v1/test", nil)
			httputil.WriteError(rec, req, tc.err)

			if rec.Code != tc.wantStatus {
				t.Fatalf("status HTTP = %d, quiero %d", rec.Code, tc.wantStatus)
			}

			var body httputil.ErrorResponse
			if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
				t.Fatalf("error decodificando respuesta JSON: %v", err)
			}

			if body.OK {
				t.Fatalf("body.OK = true, quiero false")
			}
			if body.Error == nil {
				t.Fatalf("body.Error = nil")
			}
			if body.Error.Code != tc.wantCode {
				t.Fatalf("body.Error.Code = %q, quiero %q", body.Error.Code, tc.wantCode)
			}
			if body.Error.Message != tc.wantMsg {
				t.Fatalf("body.Error.Message = %q, quiero %q", body.Error.Message, tc.wantMsg)
			}
		})
	}
}
