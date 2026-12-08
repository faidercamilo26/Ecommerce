package httpapi

import (
	"net/http"
)

// maxBodyBytes limita el tamaño del body: sin esto, un cliente podría mandarte 10 GB y tumbar el servicio.
const maxBodyBytes = 1 << 20 // 1 MiB

// TODO(M02.8) decodeJSON lee el body del request y lo deserializa en un T (¡genéricos de M01!).
//
// Debe ser ESTRICTO (defensa en profundidad):
//   - Limita el body a maxBodyBytes con http.MaxBytesReader.
//   - Rechaza campos desconocidos (json.Decoder.DisallowUnknownFields): si el front manda
//     "prise" en vez de "price", mejor un 400 que ignorarlo en silencio.
//   - Rechaza basura después del JSON: `{"a":1} {"b":2}` es inválido.
//     Pista: después de Decode, un segundo Decode debería devolver io.EOF.
//   - Body vacío → error.
//
// Cualquier error devuelto debe envolver errBadRequest: fmt.Errorf("decode body: %w: %v", errBadRequest, err)
// (fíjate: %w para el centinela y %v para el detalle — Go permite varios %w, pero aquí solo
// queremos que errors.Is reconozca errBadRequest).
func decodeJSON[T any](w http.ResponseWriter, r *http.Request) (T, error) {
	var v T
	return v, errBadRequest
}
