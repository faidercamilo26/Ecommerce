// Package app contiene los CASOS DE USO del catálogo (lo que el sistema "sabe hacer").
// Orquesta el dominio y habla con el mundo exterior SOLO a través de interfaces (puertos).
package app

import (
	"context"
	"time"

	"github.com/orbita/catalog/internal/domain"
)

// Repository es un PUERTO: lo define quien lo USA (este paquete), no quien lo implementa.
// Hoy lo implementa un mapa en memoria (adapters/memory); en M03, Postgres. Este archivo no cambiará.
type Repository interface {
	// Create guarda un producto nuevo. Si el SKU ya existe → domain.ErrSKUAlreadyExists.
	// La unicidad la garantiza el repositorio (de forma atómica), NO el caso de uso. Ver cartilla.
	Create(ctx context.Context, p domain.Product) error
	// GetByID busca por ID. Si no existe → domain.ErrNotFound.
	GetByID(ctx context.Context, id domain.ProductID) (domain.Product, error)
	// List devuelve una página de productos y el TOTAL de coincidencias (antes de paginar).
	List(ctx context.Context, f ListFilter) (items []domain.Product, total int, err error)
}

// ListFilter son los criterios de búsqueda/paginación.
type ListFilter struct {
	Query  string // texto a buscar en nombre o SKU (sin distinguir mayúsculas)
	Limit  int
	Offset int
}

// Page es el resultado paginado que devuelve ListProducts.
type Page struct {
	Items  []domain.Product
	Total  int
	Limit  int
	Offset int
}

const (
	DefaultLimit = 20
	MaxLimit     = 100
)

// Service implementa los casos de uso.
// Recibe sus dependencias por constructor (inyección de dependencias "a mano", sin frameworks).
// newID y now son funciones para poder controlarlas en los tests (IDs y relojes deterministas).
type Service struct {
	repo  Repository
	newID func() domain.ProductID
	now   func() time.Time
}

// NewService construye el servicio.
func NewService(repo Repository, newID func() domain.ProductID, now func() time.Time) *Service {
	return &Service{repo: repo, newID: newID, now: now}
}

// TODO(M02.3) CreateProduct crea un producto.
//  1. Construye el producto con domain.NewProduct usando s.newID() y s.now().
//  2. Guárdalo con s.repo.Create.
//  3. Devuelve el producto creado.
//
// Los errores deben poder identificarse con errors.Is (ErrValidation, ErrSKUAlreadyExists…).
// Puedes envolverlos con contexto ("create product: %w") pero sin romper la cadena.
func (s *Service) CreateProduct(ctx context.Context, p domain.NewProductParams) (domain.Product, error) {
	return domain.Product{}, domain.ErrNotImplemented
}

// TODO(M02.4) GetProduct busca un producto por ID.
//   - Si id está vacío → domain.ErrNotFound SIN consultar el repositorio (no gastes un viaje a la DB).
func (s *Service) GetProduct(ctx context.Context, id domain.ProductID) (domain.Product, error) {
	return domain.Product{}, domain.ErrNotImplemented
}

// TODO(M02.5) ListProducts lista productos con paginación NORMALIZADA:
//   - Limit <= 0 → DefaultLimit; Limit > MaxLimit → MaxLimit.
//   - Offset < 0 → 0.
//   - Query sin espacios al inicio/fin.
//
// Pasa el filtro ya normalizado al repositorio y devuelve un Page con Limit/Offset normalizados.
// Items nunca debe ser nil (si no hay resultados, slice vacío).
func (s *Service) ListProducts(ctx context.Context, f ListFilter) (Page, error) {
	return Page{}, domain.ErrNotImplemented
}
