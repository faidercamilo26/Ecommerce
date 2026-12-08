package httpapi

import (
	"bytes"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func testLogger(buf *bytes.Buffer) *slog.Logger {
	return slog.New(slog.NewTextHandler(buf, nil))
}

func TestRequestLogger(t *testing.T) {
	cases := []struct {
		name       string
		handler    http.HandlerFunc
		wantStatus string
	}{
		{"WriteHeader explícito", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusTeapot) }, "status=418"},
		{"solo Write (200 implícito)", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("hola")) }, "status=200"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var buf bytes.Buffer
			h := RequestLogger(testLogger(&buf))(tc.handler)

			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/v1/products?q=x", nil))

			line := buf.String()
			for _, want := range []string{`msg="http request"`, "method=GET", "path=/v1/products", tc.wantStatus, "duration="} {
				if !strings.Contains(line, want) {
					t.Errorf("el log %q no contiene %q", line, want)
				}
			}
			if strings.Count(line, "\n") != 1 {
				t.Errorf("debe haber exactamente UNA línea de log, hay: %q", line)
			}
		})
	}
}

func TestRecoverer(t *testing.T) {
	var buf bytes.Buffer
	h := Recoverer(testLogger(&buf))(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		panic("se cayó la nave")
	}))

	rec := httptest.NewRecorder()
	func() {
		defer func() {
			if v := recover(); v != nil {
				t.Fatalf("el panic se escapó del middleware: %v", v)
			}
		}()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	}()

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, quería 500", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/problem+json" {
		t.Fatalf("Content-Type = %q", ct)
	}
	if strings.Contains(rec.Body.String(), "nave") {
		t.Fatal("el valor del panic no debe llegar al cliente")
	}
	if !strings.Contains(buf.String(), "panic recovered") || !strings.Contains(buf.String(), "se cayó la nave") {
		t.Fatalf("el panic debe quedar en los logs: %q", buf.String())
	}
}

func TestRecoverer_RepanicsAbortHandler(t *testing.T) {
	var buf bytes.Buffer
	h := Recoverer(testLogger(&buf))(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		panic(http.ErrAbortHandler)
	}))

	defer func() {
		v := recover()
		err, ok := v.(error)
		if !ok || !errors.Is(err, http.ErrAbortHandler) {
			t.Fatalf("debía re-lanzar http.ErrAbortHandler, recover() = %v", v)
		}
	}()
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/", nil))
}

func TestChainOrder(t *testing.T) {
	var order []string
	mw := func(name string) func(http.Handler) http.Handler {
		return func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				order = append(order, name)
				next.ServeHTTP(w, r)
			})
		}
	}
	h := Chain(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { order = append(order, "handler") }), mw("A"), mw("B"))
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/", nil))
	if strings.Join(order, ",") != "A,B,handler" {
		t.Fatalf("orden = %v", order)
	}
}
