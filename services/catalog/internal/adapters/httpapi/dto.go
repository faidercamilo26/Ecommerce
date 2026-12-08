package httpapi

import (
	"time"

	"github.com/orbita/catalog/internal/app"
	"github.com/orbita/catalog/internal/domain"
)

// DTOs (Data Transfer Objects): la forma del JSON que viaja por la red.
// Están SEPARADOS de domain.Product a propósito: el contrato público de la API
// (que Angular consumirá en M07) no debe cambiar cada vez que cambias el dominio.
//
// Ya vienen hechos para que el contrato sea estable entre front y back.

type priceDTO struct {
	AmountCents int64  `json:"amount_cents"`
	Currency    string `json:"currency"`
}

type createProductRequest struct {
	SKU         string   `json:"sku"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Price       priceDTO `json:"price"`
	Stock       int      `json:"stock"`
}

type productResponse struct {
	ID          string    `json:"id"`
	SKU         string    `json:"sku"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Price       priceDTO  `json:"price"`
	Stock       int       `json:"stock"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type listResponse struct {
	Items  []productResponse `json:"items"`
	Total  int               `json:"total"`
	Limit  int               `json:"limit"`
	Offset int               `json:"offset"`
}

func (r createProductRequest) toParams() domain.NewProductParams {
	return domain.NewProductParams{
		SKU:         r.SKU,
		Name:        r.Name,
		Description: r.Description,
		PriceCents:  r.Price.AmountCents,
		Currency:    r.Price.Currency,
		Stock:       r.Stock,
	}
}

func toProductResponse(p domain.Product) productResponse {
	return productResponse{
		ID:          string(p.ID),
		SKU:         p.SKU,
		Name:        p.Name,
		Description: p.Description,
		Price:       priceDTO{AmountCents: p.PriceCents, Currency: p.Currency},
		Stock:       p.Stock,
		CreatedAt:   p.CreatedAt,
		UpdatedAt:   p.UpdatedAt,
	}
}

func toListResponse(pg app.Page) listResponse {
	items := make([]productResponse, 0, len(pg.Items))
	for _, p := range pg.Items {
		items = append(items, toProductResponse(p))
	}
	return listResponse{Items: items, Total: pg.Total, Limit: pg.Limit, Offset: pg.Offset}
}
