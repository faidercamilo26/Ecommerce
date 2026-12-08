package katas

import "errors"

// ErrNotFound indica que algo no existe. Es un error centinela.
var ErrNotFound = errors.New("not found")

// ValidationError es un error con DATOS: además del mensaje, dice qué campo falló.
// Quien lo reciba puede extraerlo con errors.As para, por ejemplo, responder un 400
// con el nombre del campo.
type ValidationError struct {
	Field   string
	Message string
}

// TODO(M01.5) Error hace que *ValidationError implemente la interfaz `error`.
// Formato exacto: "validation failed on <Field>: <Message>"
//
//	&ValidationError{Field: "sku", Message: "bad format"} → "validation failed on sku: bad format"
func (e *ValidationError) Error() string {
	return ""
}

// TODO(M01.6) ValidateSKU valida un código de producto (SKU).
// Formato válido: 3 letras MAYÚSCULAS, un guion y 4 dígitos. Ej: "TSH-0001", "MUG-1234".
//   - Si es válido → nil.
//   - Si no → un *ValidationError con Field "sku" y un Message que explique el problema.
//
// Restricción didáctica: hazlo SIN el paquete regexp (recorre el string).
// Pregunta extra: ¿recorres bytes o runes? ¿Por qué importa con "ÑAÑ-0001"?
func ValidateSKU(sku string) error {
	return ErrNotImplemented
}

// TODO(M01.7) FindStock busca el stock de un SKU en un mapa.
//   - Si el SKU no está → un error que ENVUELVA ErrNotFound y mencione el SKU entre comillas,
//     ej: `find stock "TSH-0001": not found`.
//   - Si el mapa es nil, debe comportarse igual que un mapa vacío (¿leer de un map nil hace panic?).
func FindStock(stock map[string]int, sku string) (int, error) {
	return 0, ErrNotImplemented
}
