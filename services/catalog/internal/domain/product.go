// Package domain es el CORAZÓN del servicio: reglas de negocio puras.
// Regla de la arquitectura hexagonal: este paquete NO importa nada de HTTP, SQL, Kafka, AWS…
// Solo librería estándar. Si algún día te tienta importar net/http aquí, para y pregúntate por qué.
package domain

import "time"

// ProductID es un tipo propio (no un string suelto) para que el compilador
// no te deje pasar, por ejemplo, un SKU donde se espera un ID.
type ProductID string

// Product es la entidad principal del catálogo.
type Product struct {
	ID          ProductID
	SKU         string
	Name        string
	Description string
	PriceCents  int64
	Currency    string
	Stock       int
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// NewProductParams son los datos "crudos" que llegan para crear un producto.
type NewProductParams struct {
	SKU         string
	Name        string
	Description string
	PriceCents  int64
	Currency    string
	Stock       int
}

// TODO(M02.1) NewProduct valida los parámetros y construye un Product.
//
// Reglas (acumula TODAS las que fallen en un *ValidationError, usando como clave el nombre del campo):
//   - "sku":         formato AAA-0000 (3 mayúsculas A-Z, guion, 4 dígitos). Puedes reutilizar tu kata.
//   - "name":        tras quitar espacios al inicio/fin, entre 3 y 120 CARACTERES (no bytes: "Café" tiene 4).
//   - "description": máximo 2000 caracteres (tras quitar espacios). Puede ser vacía.
//   - "price":       PriceCents > 0.
//   - "currency":    3 mayúsculas A-Z.
//   - "stock":       >= 0.
//
// Si todo es válido:
//   - Name y Description se guardan SIN espacios al inicio/fin.
//   - CreatedAt y UpdatedAt = now en UTC.
//   - ID = id.
//
// Pistas: strings.TrimSpace, utf8.RuneCountInString, ValidationError.Add / OrNil.
func NewProduct(id ProductID, p NewProductParams, now time.Time) (Product, error) {
	return Product{}, ErrNotImplemented
}

// TODO(M02.2) DecreaseStock descuenta unidades del inventario (se usará al reservar stock en la saga, M13).
//   - qty <= 0           → ErrInvalidQuantity.
//   - qty > p.Stock      → error que envuelva ErrInsufficientStock y diga cuánto se pidió y cuánto hay,
//     ej: "requested 5, available 2: insufficient stock". El stock NO cambia.
//   - En otro caso: resta qty y actualiza UpdatedAt = now en UTC.
//
// Fíjate: el receptor es *Product (puntero). ¿Por qué aquí sí y en Money (M01) no?
func (p *Product) DecreaseStock(qty int, now time.Time) error {
	return ErrNotImplemented
}
