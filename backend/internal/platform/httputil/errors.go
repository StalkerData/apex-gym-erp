package httputil

import (
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5/middleware"
)

// AppError representa un error de dominio o HTTP controlado con código de estado explícito.
type AppError struct {
	HTTPStatus int    `json:"-"`
	Code       string `json:"code"`
	Message    string `json:"message"`
	Details    any    `json:"details,omitempty"`
	Err        error  `json:"-"`
}

func (e *AppError) Error() string {
	if e.Err != nil {
		return e.Message + ": " + e.Err.Error()
	}
	return e.Message
}

func (e *AppError) Unwrap() error {
	return e.Err
}

// BadRequest crea un error HTTP 400.
func BadRequest(message string, details ...any) *AppError {
	return &AppError{
		HTTPStatus: http.StatusBadRequest,
		Code:       "BAD_REQUEST",
		Message:    message,
		Details:    firstOrNil(details),
	}
}

// Unauthorized crea un error HTTP 401.
func Unauthorized(message string) *AppError {
	return &AppError{
		HTTPStatus: http.StatusUnauthorized,
		Code:       "UNAUTHORIZED",
		Message:    message,
	}
}

// Forbidden crea un error HTTP 403.
func Forbidden(message string) *AppError {
	return &AppError{
		HTTPStatus: http.StatusForbidden,
		Code:       "FORBIDDEN",
		Message:    message,
	}
}

// NotFound crea un error HTTP 404.
func NotFound(message string) *AppError {
	return &AppError{
		HTTPStatus: http.StatusNotFound,
		Code:       "NOT_FOUND",
		Message:    message,
	}
}

// Conflict crea un error HTTP 409.
func Conflict(message string, details ...any) *AppError {
	return &AppError{
		HTTPStatus: http.StatusConflict,
		Code:       "CONFLICT",
		Message:    message,
		Details:    firstOrNil(details),
	}
}

// UnprocessableEntity crea un error HTTP 422.
func UnprocessableEntity(message string, details ...any) *AppError {
	return &AppError{
		HTTPStatus: http.StatusUnprocessableEntity,
		Code:       "UNPROCESSABLE_ENTITY",
		Message:    message,
		Details:    firstOrNil(details),
	}
}

// Internal crea un error HTTP 500 ocultando el detalle técnico al cliente.
func Internal(err error) *AppError {
	return &AppError{
		HTTPStatus: http.StatusInternalServerError,
		Code:       "INTERNAL_ERROR",
		Message:    "Error interno del servidor",
		Err:        err,
	}
}

// ServiceUnavailable crea un error HTTP 503.
func ServiceUnavailable(message string, err error) *AppError {
	return &AppError{
		HTTPStatus: http.StatusServiceUnavailable,
		Code:       "SERVICE_UNAVAILABLE",
		Message:    message,
		Err:        err,
	}
}

// HTTPStatus extrae el código HTTP correspondiente a err (500 por defecto).
func HTTPStatus(err error) int {
	var appErr *AppError
	if errors.As(err, &appErr) && appErr.HTTPStatus != 0 {
		return appErr.HTTPStatus
	}
	return http.StatusInternalServerError
}

// ErrorResponse representa el envoltorio JSON estándar para respuestas con error.
type ErrorResponse struct {
	OK        bool      `json:"ok"`
	Error     *AppError `json:"error"`
	RequestID string    `json:"request_id,omitempty"`
}

// WriteError serializa err en formato JSON estándar usando el código HTTP mapeado.
func WriteError(w http.ResponseWriter, r *http.Request, err error) {
	var appErr *AppError
	if !errors.As(err, &appErr) {
		appErr = Internal(err)
	}

	status := appErr.HTTPStatus
	if status == 0 {
		status = http.StatusInternalServerError
	}

	var reqID string
	if r != nil {
		reqID = middleware.GetReqID(r.Context())
	}

	writeJSONRaw(w, status, ErrorResponse{
		OK:        false,
		Error:     appErr,
		RequestID: reqID,
	})
}

func firstOrNil(items []any) any {
	if len(items) == 0 {
		return nil
	}
	return items[0]
}
