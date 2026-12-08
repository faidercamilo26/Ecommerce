// Command catalog arranca el servicio de catálogo.
//
// main.go es la "COMPOSITION ROOT": el único lugar donde se conocen TODAS las piezas
// concretas (qué repositorio, qué logger, qué puerto) y se conectan entre sí.
// El resto del código solo conoce interfaces.
package main

import (
	"crypto/rand"
	"errors"
	"log/slog"
	"os"

	"github.com/orbita/catalog/internal/domain"
)

func main() {
	if err := run(); err != nil {
		slog.Error("catalog stopped with error", "err", err)
		os.Exit(1)
	}
}

// TODO(M02.14) run arma y arranca el servicio. Pasos:
//
//  1. Logger: slog.New(slog.NewJSONHandler(os.Stdout, nil)). Logs en JSON = fáciles de indexar (M17).
//  2. Contexto que se cancela con Ctrl+C o SIGTERM (lo que manda Docker/Kubernetes al apagar):
//     signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
//  3. Wiring: memory.New() → app.NewService(repo, newID, time.Now) → httpapi.NewHandler(svc, logger)
//  4. Handler final: httpapi.Chain(h.Routes(), httpapi.Recoverer(logger), httpapi.RequestLogger(logger))
//  5. &http.Server{Addr: ":"+getenv("PORT", "8081"), Handler: ..., y TIMEOUTS:
//     ReadHeaderTimeout 5s, ReadTimeout 10s, WriteTimeout 15s, IdleTimeout 60s}
//     (sin timeouts, un cliente lento puede retener conexiones para siempre: ataque Slowloris).
//  6. Arranca srv.ListenAndServe() en una goroutine y manda su error a un canal.
//  7. select: espera <-ctx.Done() (señal de apagado) o un error del canal.
//     Ojo: ListenAndServe devuelve http.ErrServerClosed al apagar normalmente — eso NO es un error.
//  8. GRACEFUL SHUTDOWN: srv.Shutdown(ctxConTimeout10s) — deja de aceptar conexiones nuevas
//     y espera a que terminen las que están en curso.
//
// Mira el ejemplo parecido en la cartilla (sección "Graceful shutdown").
func run() error {
	return errors.New("TODO(M02.14): implementa run() en cmd/catalog/main.go")
}

// newID genera IDs aleatorios de 26 caracteres (base32) con crypto/rand. (Ya hecho.)
// En M03 lo cambiaremos por UUIDv7 (ordenables por tiempo = mejores índices en Postgres).
func newID() domain.ProductID {
	return domain.ProductID(rand.Text())
}

// getenv lee una variable de entorno con valor por defecto (config 12-factor). (Ya hecho.)
func getenv(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return fallback
}
