package domain

import (
	"errors"
	"maps"
	"slices"
	"strings"
	"testing"
	"time"
)

var bogota = time.FixedZone("COT", -5*3600)

func validParams() NewProductParams {
	return NewProductParams{
		SKU:         "TSH-0001",
		Name:        "  Camiseta Órbita  ",
		Description: " Algodón orgánico ",
		PriceCents:  4990,
		Currency:    "USD",
		Stock:       10,
	}
}

func TestNewProduct_Valid(t *testing.T) {
	now := time.Date(2026, 12, 8, 10, 0, 0, 0, bogota)

	p, err := NewProduct("p-1", validParams(), now)
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}

	want := Product{
		ID: "p-1", SKU: "TSH-0001", Name: "Camiseta Órbita", Description: "Algodón orgánico",
		PriceCents: 4990, Currency: "USD", Stock: 10,
		CreatedAt: now.UTC(), UpdatedAt: now.UTC(),
	}
	if p != want {
		t.Fatalf("\n got  %+v\n want %+v", p, want)
	}
	if p.CreatedAt.Location() != time.UTC {
		t.Fatalf("CreatedAt debe estar en UTC, está en %v", p.CreatedAt.Location())
	}
}

func TestNewProduct_EdgeCasesValid(t *testing.T) {
	p := validParams()
	p.Name = "Té!"                            // 3 caracteres, 4 bytes
	p.Stock = 0                               // sin stock es válido
	p.PriceCents = 1                          // mínimo
	p.Description = strings.Repeat("ñ", 2000) // 2000 caracteres, 4000 bytes
	if _, err := NewProduct("p-1", p, time.Now()); err != nil {
		t.Fatalf("debería ser válido: %v", err)
	}
}

func TestNewProduct_CollectsAllErrors(t *testing.T) {
	bad := NewProductParams{
		SKU:         "tsh-1",
		Name:        "  ab  ",
		Description: strings.Repeat("x", 2001),
		PriceCents:  0,
		Currency:    "usd",
		Stock:       -1,
	}
	_, err := NewProduct("p-1", bad, time.Now())

	if !errors.Is(err, ErrValidation) {
		t.Fatalf("err = %v, quería ErrValidation", err)
	}
	var vErr *ValidationError
	if !errors.As(err, &vErr) {
		t.Fatalf("err debe ser *ValidationError, es %T", err)
	}
	got := slices.Sorted(maps.Keys(vErr.Fields))
	want := []string{"currency", "description", "name", "price", "sku", "stock"}
	if !slices.Equal(got, want) {
		t.Fatalf("campos con error = %v, quería %v", got, want)
	}
}

func TestNewProduct_NameTooLong(t *testing.T) {
	p := validParams()
	p.Name = strings.Repeat("a", 121)
	_, err := NewProduct("p-1", p, time.Now())
	var vErr *ValidationError
	if !errors.As(err, &vErr) || vErr.Fields["name"] == "" {
		t.Fatalf("quería error en name, got %v", err)
	}
}

func TestDecreaseStock(t *testing.T) {
	created := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	later := time.Date(2026, 1, 2, 9, 0, 0, 0, bogota)

	newP := func() Product {
		p, err := NewProduct("p-1", validParams(), created)
		if err != nil {
			t.Fatalf("NewProduct: %v", err)
		}
		return p
	}

	t.Run("ok", func(t *testing.T) {
		p := newP()
		if err := p.DecreaseStock(4, later); err != nil {
			t.Fatalf("err = %v", err)
		}
		if p.Stock != 6 || !p.UpdatedAt.Equal(later) || p.UpdatedAt.Location() != time.UTC {
			t.Fatalf("got stock=%d updated=%v", p.Stock, p.UpdatedAt)
		}
	})

	t.Run("todo el stock", func(t *testing.T) {
		p := newP()
		if err := p.DecreaseStock(10, later); err != nil || p.Stock != 0 {
			t.Fatalf("got (%v, stock=%d)", err, p.Stock)
		}
	})

	t.Run("cantidad inválida", func(t *testing.T) {
		for _, q := range []int{0, -3} {
			p := newP()
			if err := p.DecreaseStock(q, later); !errors.Is(err, ErrInvalidQuantity) {
				t.Fatalf("qty=%d err=%v", q, err)
			}
		}
	})

	t.Run("stock insuficiente", func(t *testing.T) {
		p := newP()
		err := p.DecreaseStock(11, later)
		if !errors.Is(err, ErrInsufficientStock) {
			t.Fatalf("err = %v", err)
		}
		if !strings.Contains(err.Error(), "11") || !strings.Contains(err.Error(), "10") {
			t.Fatalf("el mensaje %q debe decir cuánto se pidió y cuánto hay", err)
		}
		if p.Stock != 10 || !p.UpdatedAt.Equal(created) {
			t.Fatalf("un fallo NO debe modificar el producto: %+v", p)
		}
	})
}
