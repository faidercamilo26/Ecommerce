// Package memory es un ADAPTADOR: implementa el puerto app.Repository guardando todo en RAM.
// Sirve para arrancar rápido y para tests. En M03 escribirás el adaptador de Postgres
// y este seguirá existiendo (los tests de contrato correrán contra ambos).
package memory

import (
	"context"
	"sync"

	"github.com/orbita/catalog/internal/app"
	"github.com/orbita/catalog/internal/domain"
)

// Verificación en compilación: *Repository implementa app.Repository.
var _ app.Repository = (*Repository)(nil)

// Repository es seguro para uso CONCURRENTE: el servidor HTTP atiende cada request
// en su propia goroutine, así que varias pueden llamar Create/List a la vez.
type Repository struct {
	mu    sync.RWMutex
	byID  map[domain.ProductID]domain.Product
	bySKU map[string]domain.ProductID
	order []domain.ProductID // orden de inserción, para listar de forma estable
}

// New crea un repositorio vacío listo para usar.
func New() *Repository {
	return &Repository{
		byID:  make(map[domain.ProductID]domain.Product),
		bySKU: make(map[string]domain.ProductID),
	}
}

// TODO(M02.6a) Create guarda un producto.
//   - Si ctx ya fue cancelado, devuelve ctx.Err() sin hacer nada.
//   - Si el SKU ya existe → domain.ErrSKUAlreadyExists.
//   - Actualiza los tres índices (byID, bySKU, order).
//
// La verificación del SKU y la escritura deben ocurrir bajo el MISMO lock (¿por qué? ver cartilla).
func (r *Repository) Create(ctx context.Context, p domain.Product) error {
	return domain.ErrNotImplemented
}

// TODO(M02.6b) GetByID busca por ID.
//   - ctx cancelado → ctx.Err().
//   - No existe → domain.ErrNotFound.
//
// Usa un lock de LECTURA (varias lecturas pueden ocurrir en paralelo).
func (r *Repository) GetByID(ctx context.Context, id domain.ProductID) (domain.Product, error) {
	return domain.Product{}, domain.ErrNotImplemented
}

// TODO(M02.6c) List filtra y pagina.
//   - ctx cancelado → ctx.Err().
//   - Si f.Query no está vacío: incluye solo productos cuyo Name o SKU CONTENGA el texto,
//     sin distinguir mayúsculas/minúsculas ("TAZA" encuentra "Taza Nebulosa").
//   - Orden: el de inserción.
//   - total = cuántos coinciden ANTES de paginar.
//   - Aplica Offset y Limit (confía en que vienen normalizados del servicio, pero NO hagas panic
//     si offset > total: devuelve un slice vacío no nil).
func (r *Repository) List(ctx context.Context, f app.ListFilter) ([]domain.Product, int, error) {
	return nil, 0, domain.ErrNotImplemented
}
