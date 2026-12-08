package httpapi

import (
	"log/slog"
	"net/http"
)

// Un MIDDLEWARE es una función que envuelve un http.Handler y devuelve otro:
//
//	func(next http.Handler) http.Handler
//
// Permite agregar comportamiento transversal (logs, panics, auth, CORS, métricas…)
// sin tocar los handlers. Se encadenan como capas de cebolla.

// statusRecorder envuelve el ResponseWriter para "espiar" el código de estado que escribe el handler,
// porque http.ResponseWriter no permite leerlo después.
type statusRecorder struct {
	http.ResponseWriter
	status int
}

// TODO(M02.12a) WriteHeader debe guardar el código en rec.status y luego delegar al ResponseWriter real.
func (rec *statusRecorder) WriteHeader(code int) {
	rec.ResponseWriter.WriteHeader(code)
}

// TODO(M02.12b) RequestLogger registra UNA línea por request, al terminar, con nivel Info y mensaje "http request":
//
//		attrs: "method", "path", "status" (int), "duration" (time.Duration)
//
//	  - Si el handler nunca llama WriteHeader (solo Write), el status implícito es 200.
//	    ¿Con qué valor deberías inicializar statusRecorder.status?
//	  - Usa log.LogAttrs(r.Context(), slog.LevelInfo, "http request", slog.String(...), ...) — es la
//	    forma más eficiente de slog (evita reflexión).
func RequestLogger(log *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return next
	}
}

// TODO(M02.13) Recoverer atrapa panics en los handlers para que UN request roto no tumbe el servidor:
//   - defer + recover().
//   - Si hubo panic: regístralo con log.ErrorContext (mensaje "panic recovered", attr "panic" con el valor)
//     y responde 500 con writeProblem (Detail "internal error").
//   - Excepción: si el valor es http.ErrAbortHandler, vuelve a hacer panic con él (es la forma
//     oficial de abortar una respuesta y el servidor la maneja).
func Recoverer(log *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return next
	}
}

// Chain aplica middlewares en orden: Chain(h, A, B) == A(B(h)) → A es la capa más externa. (Ya hecho.)
func Chain(h http.Handler, mws ...func(http.Handler) http.Handler) http.Handler {
	for i := len(mws) - 1; i >= 0; i-- {
		h = mws[i](h)
	}
	return h
}
