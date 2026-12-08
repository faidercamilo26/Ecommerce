package domain

import (
	"errors"
	"slices"
	"strings"
)

// ErrNotImplemented lo devuelven los stubs pendientes.
var ErrNotImplemented = errors.New("TODO: no implementado")

// Errores del dominio. Las capas de afuera (HTTP, Kafka) los traducen a SU idioma
// (404, 409, mensaje de rechazo…); el dominio no sabe nada de HTTP.
var (
	ErrNotFound          = errors.New("product not found")
	ErrSKUAlreadyExists  = errors.New("sku already exists")
	ErrInvalidQuantity   = errors.New("invalid quantity")
	ErrInsufficientStock = errors.New("insufficient stock")
	ErrValidation        = errors.New("validation failed")
)

// ValidationError acumula TODOS los problemas de validación por campo,
// para que el usuario los vea todos de una vez (y no uno por intento).
//
// Ya viene implementado: estúdialo, es un patrón que vas a reutilizar.
type ValidationError struct {
	Fields map[string]string
}

// Add registra un problema en un campo. Si el campo ya tenía uno, conserva el primero.
func (e *ValidationError) Add(field, msg string) {
	if e.Fields == nil {
		e.Fields = make(map[string]string)
	}
	if _, exists := e.Fields[field]; !exists {
		e.Fields[field] = msg
	}
}

// OrNil devuelve nil si no hubo problemas, o el propio error si los hubo.
// Ojo: devuelve `error` (interfaz), no *ValidationError. Lee en la cartilla
// "la trampa del nil tipado" para entender por qué esto importa.
func (e *ValidationError) OrNil() error {
	if len(e.Fields) == 0 {
		return nil
	}
	return e
}

// Error arma un mensaje determinista (campos ordenados alfabéticamente).
func (e *ValidationError) Error() string {
	keys := make([]string, 0, len(e.Fields))
	for k := range e.Fields {
		keys = append(keys, k)
	}
	slices.Sort(keys)

	var b strings.Builder
	b.WriteString("validation failed: ")
	for i, k := range keys {
		if i > 0 {
			b.WriteString("; ")
		}
		b.WriteString(k + ": " + e.Fields[k])
	}
	return b.String()
}

// Is permite que errors.Is(err, ErrValidation) sea true para cualquier *ValidationError.
func (e *ValidationError) Is(target error) bool {
	return target == ErrValidation
}
