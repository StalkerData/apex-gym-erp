package httputil

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5/middleware"
)

// SuccessResponse representa el envoltorio JSON estándar para respuestas exitosas.
type SuccessResponse struct {
	OK        bool   `json:"ok"`
	Data      any    `json:"data,omitempty"`
	RequestID string `json:"request_id,omitempty"`
}

// JSON escribe una respuesta JSON exitosa con el envoltorio estándar.
func JSON(w http.ResponseWriter, r *http.Request, status int, data any) {
	var reqID string
	if r != nil {
		reqID = middleware.GetReqID(r.Context())
	}

	writeJSONRaw(w, status, SuccessResponse{
		OK:        true,
		Data:      data,
		RequestID: reqID,
	})
}

// DecodeJSON decodifica el cuerpo JSON de la petición en dst.
func DecodeJSON(r *http.Request, dst any) error {
	if r.Body == nil {
		return BadRequest("El cuerpo de la petición no puede estar vacío")
	}

	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(dst); err != nil {
		return BadRequest("JSON inválido en el cuerpo de la petición")
	}

	return nil
}

func writeJSONRaw(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
