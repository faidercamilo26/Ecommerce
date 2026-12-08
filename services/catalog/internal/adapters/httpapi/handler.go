// Package httpapi es el ADAPTADOR de entrada HTTP: traduce HTTP ↔ casos de uso.
// Aquí NO hay reglas de negocio: solo parsear, llamar al servicio y responder.
package httpapi

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/orbita/catalog/internal/app"
	"github.com/orbita/catalog/internal/domain"
)

// CatalogService es lo que este adaptador NECESITA del núcleo. Se define aquí (en el consumidor)
// y no en app: así los tests del handler usan un fake sin tocar repositorios ni dominio.
// *app.Service la satisface sin saberlo.
type CatalogService interface {
	CreateProduct(ctx context.Context, p domain.NewProductParams) (domain.Product, error)
	GetProduct(ctx context.Context, id domain.ProductID) (domain.Product, error)
	ListProducts(ctx context.Context, f app.ListFilter) (app.Page, error)
}

var _ CatalogService = (*app.Service)(nil)

type Handler struct {
	svc CatalogService
	log *slog.Logger
}

func NewHandler(svc CatalogService, log *slog.Logger) *Handler {
	return &Handler{svc: svc, log: log}
}

// Routes registra las rutas. Desde Go 1.22 el ServeMux estándar entiende métodos y
// comodines ("GET /v1/products/{id}"), así que no necesitamos chi/gin/echo.
func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", h.healthz)
	mux.HandleFunc("POST /v1/products", h.createProduct)
	mux.HandleFunc("GET /v1/products", h.listProducts)
	mux.HandleFunc("GET /v1/products/{id}", h.getProduct)
	return mux
}

func (h *Handler) healthz(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// TODO(M02.9) createProduct — POST /v1/products
//  1. Decodifica el body a createProductRequest con decodeJSON.
//  2. Llama a h.svc.CreateProduct con req.toParams() y el contexto DEL REQUEST (r.Context()).
//  3. Éxito → 201 Created, header Location: /v1/products/{id}, body = toProductResponse(p).
//
// Cualquier error → h.fail(w, r, err) y return.
func (h *Handler) createProduct(w http.ResponseWriter, r *http.Request) {
	h.fail(w, r, domain.ErrNotImplemented)
}

// TODO(M02.10) getProduct — GET /v1/products/{id}
// Obtén el id con r.PathValue("id"). Éxito → 200 con toProductResponse.
func (h *Handler) getProduct(w http.ResponseWriter, r *http.Request) {
	h.fail(w, r, domain.ErrNotImplemented)
}

// TODO(M02.11) listProducts — GET /v1/products?q=taza&limit=10&offset=20
//   - q, limit y offset son opcionales. Ausentes → valor cero (el servicio pone los defaults).
//   - limit/offset presentes pero no numéricos ("diez") → 400 (envuelve errBadRequest).
//   - Éxito → 200 con toListResponse(page).
//
// Pistas: r.URL.Query().Get("limit"), strconv.Atoi.
func (h *Handler) listProducts(w http.ResponseWriter, r *http.Request) {
	h.fail(w, r, domain.ErrNotImplemented)
}
