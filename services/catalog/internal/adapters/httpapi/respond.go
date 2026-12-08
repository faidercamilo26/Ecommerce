package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
)

// errBadRequest marca errores causados por un request mal formado (JSON roto, query inválida…).
// Envuélvelo con %w para que fail() responda 400.
var errBadRequest = errors.New("bad request")

// problem sigue el estándar RFC 9457 "Problem Details for HTTP APIs".
// Es el formato de error que usarán TODOS los servicios de Órbita, así el front
// tiene una sola forma de leer errores.
//
//	HTTP/1.1 422 Unprocessable Entity
//	Content-Type: application/problem+json
//	{"type":"about:blank","title":"Validation failed","status":422,
//	 "detail":"validation failed: price: must be greater than 0","errors":{"price":"must be greater than 0"}}
type problem struct {
	Type   string            `json:"type"`
	Title  string            `json:"title"`
	Status int               `json:"status"`
	Detail string            `json:"detail,omitempty"`
	Errors map[string]string `json:"errors,omitempty"`
}

// writeJSON serializa v como JSON con el status dado. (Ya hecho.)
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// writeProblem escribe una respuesta de error RFC 9457. (Ya hecho.)
func writeProblem(w http.ResponseWriter, p problem) {
	if p.Type == "" {
		p.Type = "about:blank"
	}
	if p.Title == "" {
		p.Title = http.StatusText(p.Status)
	}
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(p.Status)
	_ = json.NewEncoder(w).Encode(p)
}

// TODO(M02.7) fail traduce un error de cualquier capa a una respuesta HTTP. Es el ÚNICO lugar
// donde se decide qué código HTTP corresponde a cada error del dominio.
//
//	domain.ErrValidation        → 422, Title "Validation failed", Detail = err.Error(),
//	                              Errors = los Fields del *domain.ValidationError (usa errors.As)
//	errBadRequest               → 400, Detail = err.Error()
//	domain.ErrNotFound          → 404, Detail = err.Error()
//	domain.ErrSKUAlreadyExists  → 409, Detail = err.Error()
//	cualquier otro              → 500, Detail "internal error" — ¡NUNCA el err.Error() real!
//	                              (puede filtrar detalles internos: SQL, rutas, hosts).
//	                              En su lugar, regístralo con h.log.ErrorContext(r.Context(), ...)
//	                              incluyendo el error, el método y la ruta.
func (h *Handler) fail(w http.ResponseWriter, r *http.Request, err error) {
	writeProblem(w, problem{Status: http.StatusNotImplemented, Detail: "TODO(M02.7)"})
}
