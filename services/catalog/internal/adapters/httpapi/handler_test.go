package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/orbita/catalog/internal/app"
	"github.com/orbita/catalog/internal/domain"
)

// fakeService permite controlar exactamente qué responde el "núcleo" en cada test.
type fakeService struct {
	createFn func(domain.NewProductParams) (domain.Product, error)
	getFn    func(domain.ProductID) (domain.Product, error)
	listFn   func(app.ListFilter) (app.Page, error)
	gotCtx   context.Context
}

func (f *fakeService) CreateProduct(ctx context.Context, p domain.NewProductParams) (domain.Product, error) {
	f.gotCtx = ctx
	return f.createFn(p)
}
func (f *fakeService) GetProduct(ctx context.Context, id domain.ProductID) (domain.Product, error) {
	f.gotCtx = ctx
	return f.getFn(id)
}
func (f *fakeService) ListProducts(ctx context.Context, fl app.ListFilter) (app.Page, error) {
	f.gotCtx = ctx
	return f.listFn(fl)
}

var sampleTime = time.Date(2026, 12, 8, 15, 4, 5, 0, time.UTC)

func sampleProduct() domain.Product {
	return domain.Product{
		ID: "p-42", SKU: "MUG-0001", Name: "Taza Nebulosa", Description: "Cerámica",
		PriceCents: 1500, Currency: "USD", Stock: 7, CreatedAt: sampleTime, UpdatedAt: sampleTime,
	}
}

func newServer(svc CatalogService, logBuf *bytes.Buffer) http.Handler {
	var w io.Writer = io.Discard
	if logBuf != nil {
		w = logBuf
	}
	return NewHandler(svc, slog.New(slog.NewTextHandler(w, nil))).Routes()
}

// reqCtxKey marca el contexto del request para verificar que el handler lo propaga.
type reqCtxKey struct{}

func do(t *testing.T, h http.Handler, method, target, body string) *httptest.ResponseRecorder {
	t.Helper()
	var rd io.Reader
	if body != "" {
		rd = strings.NewReader(body)
	}
	req := httptest.NewRequest(method, target, rd)
	req = req.WithContext(context.WithValue(req.Context(), reqCtxKey{}, "request-ctx"))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func decodeProblem(t *testing.T, rec *httptest.ResponseRecorder) problem {
	t.Helper()
	if ct := rec.Header().Get("Content-Type"); ct != "application/problem+json" {
		t.Fatalf("Content-Type = %q, quería application/problem+json (body: %s)", ct, rec.Body)
	}
	var p problem
	if err := json.Unmarshal(rec.Body.Bytes(), &p); err != nil {
		t.Fatalf("body no es JSON: %v", err)
	}
	return p
}

// ---------- POST /v1/products ----------

const validBody = `{"sku":"MUG-0001","name":"Taza Nebulosa","description":"Cerámica","price":{"amount_cents":1500,"currency":"USD"},"stock":7}`

func TestCreateProduct_Created(t *testing.T) {
	var got domain.NewProductParams
	svc := &fakeService{createFn: func(p domain.NewProductParams) (domain.Product, error) {
		got = p
		return sampleProduct(), nil
	}}

	rec := do(t, newServer(svc, nil), http.MethodPost, "/v1/products", validBody)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, quería 201 (body: %s)", rec.Code, rec.Body)
	}
	if loc := rec.Header().Get("Location"); loc != "/v1/products/p-42" {
		t.Fatalf("Location = %q", loc)
	}
	want := domain.NewProductParams{SKU: "MUG-0001", Name: "Taza Nebulosa", Description: "Cerámica", PriceCents: 1500, Currency: "USD", Stock: 7}
	if got != want {
		t.Fatalf("params al servicio = %+v", got)
	}
	if svc.gotCtx == nil || svc.gotCtx.Value(reqCtxKey{}) != "request-ctx" {
		t.Fatal("debes pasar r.Context() al servicio")
	}

	wantJSON := `{"id":"p-42","sku":"MUG-0001","name":"Taza Nebulosa","description":"Cerámica","price":{"amount_cents":1500,"currency":"USD"},"stock":7,"created_at":"2026-12-08T15:04:05Z","updated_at":"2026-12-08T15:04:05Z"}`
	if strings.TrimSpace(rec.Body.String()) != wantJSON {
		t.Fatalf("body:\n got  %s\n want %s", rec.Body, wantJSON)
	}
}

func TestCreateProduct_BadBodies(t *testing.T) {
	svc := &fakeService{createFn: func(domain.NewProductParams) (domain.Product, error) {
		t.Fatal("con un body inválido no se debe llamar al servicio")
		return domain.Product{}, nil
	}}
	h := newServer(svc, nil)

	bodies := map[string]string{
		"vacío":             "",
		"JSON roto":         `{"sku":`,
		"campo desconocido": `{"sku":"MUG-0001","prise":10}`,
		"basura al final":   validBody + `{"x":1}`,
		"tipo incorrecto":   `{"stock":"diez"}`,
		"demasiado grande":  `{"name":"` + strings.Repeat("a", maxBodyBytes) + `"}`,
	}
	for name, body := range bodies {
		t.Run(name, func(t *testing.T) {
			rec := do(t, h, http.MethodPost, "/v1/products", body)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, quería 400 (body: %s)", rec.Code, rec.Body)
			}
			if p := decodeProblem(t, rec); p.Status != 400 {
				t.Fatalf("problem.status = %d", p.Status)
			}
		})
	}
}

func TestCreateProduct_ErrorMapping(t *testing.T) {
	vErr := &domain.ValidationError{}
	vErr.Add("price", "must be greater than 0")

	tests := []struct {
		name       string
		err        error
		wantStatus int
		wantFields map[string]string
	}{
		{"validación", fmt.Errorf("create product: %w", vErr), 422, map[string]string{"price": "must be greater than 0"}},
		{"duplicado", fmt.Errorf("create product: %w", domain.ErrSKUAlreadyExists), 409, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := &fakeService{createFn: func(domain.NewProductParams) (domain.Product, error) { return domain.Product{}, tt.err }}
			rec := do(t, newServer(svc, nil), http.MethodPost, "/v1/products", validBody)
			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, quería %d", rec.Code, tt.wantStatus)
			}
			p := decodeProblem(t, rec)
			if p.Status != tt.wantStatus || p.Title == "" || p.Type == "" {
				t.Fatalf("problem incompleto: %+v", p)
			}
			if tt.wantFields != nil && (len(p.Errors) != 1 || p.Errors["price"] != tt.wantFields["price"]) {
				t.Fatalf("errors = %v, quería %v", p.Errors, tt.wantFields)
			}
		})
	}
}

func TestInternalErrorIsNotLeaked(t *testing.T) {
	secret := errors.New("pq: connection refused to 10.0.0.12:5432")
	svc := &fakeService{getFn: func(domain.ProductID) (domain.Product, error) { return domain.Product{}, secret }}
	var logs bytes.Buffer

	rec := do(t, newServer(svc, &logs), http.MethodGet, "/v1/products/x", "")

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, quería 500", rec.Code)
	}
	if strings.Contains(rec.Body.String(), "10.0.0.12") {
		t.Fatalf("¡filtraste detalles internos al cliente!: %s", rec.Body)
	}
	if p := decodeProblem(t, rec); p.Detail != "internal error" {
		t.Fatalf("detail = %q", p.Detail)
	}
	if !strings.Contains(logs.String(), "10.0.0.12") {
		t.Fatalf("el error real SÍ debe quedar en los logs; logs = %q", logs.String())
	}
}

// ---------- GET /v1/products/{id} ----------

func TestGetProduct(t *testing.T) {
	var gotID domain.ProductID
	svc := &fakeService{getFn: func(id domain.ProductID) (domain.Product, error) {
		gotID = id
		if id == "p-42" {
			return sampleProduct(), nil
		}
		return domain.Product{}, domain.ErrNotFound
	}}
	h := newServer(svc, nil)

	rec := do(t, h, http.MethodGet, "/v1/products/p-42", "")
	if rec.Code != http.StatusOK || gotID != "p-42" {
		t.Fatalf("status = %d, id = %q", rec.Code, gotID)
	}
	var body productResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil || body.ID != "p-42" || body.Price.AmountCents != 1500 {
		t.Fatalf("body = %s (%v)", rec.Body, err)
	}

	rec = do(t, h, http.MethodGet, "/v1/products/nope", "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, quería 404", rec.Code)
	}
	decodeProblem(t, rec)
}

// ---------- GET /v1/products ----------

func TestListProducts(t *testing.T) {
	var got app.ListFilter
	svc := &fakeService{listFn: func(f app.ListFilter) (app.Page, error) {
		got = f
		return app.Page{Items: []domain.Product{sampleProduct()}, Total: 31, Limit: 10, Offset: 20}, nil
	}}
	h := newServer(svc, nil)

	rec := do(t, h, http.MethodGet, "/v1/products?q=taza&limit=10&offset=20", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d (body: %s)", rec.Code, rec.Body)
	}
	if got != (app.ListFilter{Query: "taza", Limit: 10, Offset: 20}) {
		t.Fatalf("filtro = %+v", got)
	}
	var body listResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Total != 31 || body.Limit != 10 || body.Offset != 20 || len(body.Items) != 1 {
		t.Fatalf("body = %+v", body)
	}

	rec = do(t, h, http.MethodGet, "/v1/products", "")
	if rec.Code != http.StatusOK || got != (app.ListFilter{}) {
		t.Fatalf("sin parámetros: status=%d filtro=%+v", rec.Code, got)
	}
}

func TestListProducts_EmptyIsArray(t *testing.T) {
	svc := &fakeService{listFn: func(app.ListFilter) (app.Page, error) { return app.Page{Items: []domain.Product{}, Limit: 20}, nil }}
	rec := do(t, newServer(svc, nil), http.MethodGet, "/v1/products", "")
	if !strings.Contains(rec.Body.String(), `"items":[]`) {
		t.Fatalf("una lista vacía debe ser [] y no null: %s", rec.Body)
	}
}

func TestListProducts_BadQuery(t *testing.T) {
	svc := &fakeService{listFn: func(app.ListFilter) (app.Page, error) {
		t.Fatal("no se debe llamar al servicio con parámetros inválidos")
		return app.Page{}, nil
	}}
	for _, q := range []string{"limit=diez", "offset=1.5", "limit=10&offset=abc"} {
		rec := do(t, newServer(svc, nil), http.MethodGet, "/v1/products?"+q, "")
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("%s: status = %d, quería 400", q, rec.Code)
		}
	}
}
