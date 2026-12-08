package memory

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/orbita/catalog/internal/app"
	"github.com/orbita/catalog/internal/domain"
)

func product(id, sku, name string) domain.Product {
	return domain.Product{ID: domain.ProductID(id), SKU: sku, Name: name, PriceCents: 100, Currency: "USD"}
}

func TestCreateAndGet(t *testing.T) {
	ctx := context.Background()
	r := New()

	p := product("1", "MUG-0001", "Taza Nebulosa")
	if err := r.Create(ctx, p); err != nil {
		t.Fatalf("Create: %v", err)
	}
	got, err := r.GetByID(ctx, "1")
	if err != nil || got != p {
		t.Fatalf("GetByID = (%+v, %v)", got, err)
	}
	if _, err := r.GetByID(ctx, "2"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("err = %v, quería ErrNotFound", err)
	}
}

func TestCreate_DuplicateSKU(t *testing.T) {
	ctx := context.Background()
	r := New()
	if err := r.Create(ctx, product("1", "MUG-0001", "Taza")); err != nil {
		t.Fatal(err)
	}
	err := r.Create(ctx, product("2", "MUG-0001", "Otra taza"))
	if !errors.Is(err, domain.ErrSKUAlreadyExists) {
		t.Fatalf("err = %v, quería ErrSKUAlreadyExists", err)
	}
	if _, err := r.GetByID(ctx, "2"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatal("el duplicado no debe haberse guardado")
	}
}

func seed(t *testing.T, r *Repository) {
	t.Helper()
	data := []domain.Product{
		product("1", "MUG-0001", "Taza Nebulosa"),
		product("2", "TSH-0001", "Camiseta Órbita"),
		product("3", "MUG-0002", "Taza Supernova"),
		product("4", "CAP-0001", "Gorra Cometa"),
		product("5", "TSH-0002", "Camiseta TAZA edición especial"),
	}
	for _, p := range data {
		if err := r.Create(context.Background(), p); err != nil {
			t.Fatal(err)
		}
	}
}

func ids(ps []domain.Product) string {
	s := ""
	for _, p := range ps {
		s += string(p.ID)
	}
	return s
}

func TestList(t *testing.T) {
	r := New()
	seed(t, r)
	ctx := context.Background()

	tests := []struct {
		name      string
		f         app.ListFilter
		wantIDs   string
		wantTotal int
	}{
		{"todo", app.ListFilter{Limit: 10}, "12345", 5},
		{"paginado", app.ListFilter{Limit: 2, Offset: 1}, "23", 5},
		{"última página parcial", app.ListFilter{Limit: 2, Offset: 4}, "5", 5},
		{"offset fuera de rango", app.ListFilter{Limit: 2, Offset: 99}, "", 5},
		{"búsqueda por nombre sin mayúsculas", app.ListFilter{Query: "taza", Limit: 10}, "135", 3},
		{"búsqueda por SKU", app.ListFilter{Query: "mug-", Limit: 10}, "13", 2},
		{"búsqueda + paginación", app.ListFilter{Query: "TAZA", Limit: 1, Offset: 1}, "3", 3},
		{"búsqueda con tilde", app.ListFilter{Query: "órbita", Limit: 10}, "2", 1},
		{"sin resultados", app.ListFilter{Query: "zzz", Limit: 10}, "", 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			items, total, err := r.List(ctx, tt.f)
			if err != nil {
				t.Fatalf("err = %v", err)
			}
			if items == nil {
				t.Fatal("items no debe ser nil")
			}
			if got := ids(items); got != tt.wantIDs || total != tt.wantTotal {
				t.Fatalf("got ids=%q total=%d, quería ids=%q total=%d", got, total, tt.wantIDs, tt.wantTotal)
			}
		})
	}
}

func TestCanceledContext(t *testing.T) {
	r := New()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if err := r.Create(ctx, product("1", "MUG-0001", "Taza")); !errors.Is(err, context.Canceled) {
		t.Fatalf("Create: err = %v", err)
	}
	if _, err := r.GetByID(ctx, "1"); !errors.Is(err, context.Canceled) {
		t.Fatalf("GetByID: err = %v", err)
	}
	if _, _, err := r.List(ctx, app.ListFilter{Limit: 1}); !errors.Is(err, context.Canceled) {
		t.Fatalf("List: err = %v", err)
	}
}

// Corre con -race (make check-m02 ya lo hace). 50 goroutines intentan crear el MISMO SKU:
// exactamente una debe ganar. Si verificas y escribes con locks distintos, esto falla.
func TestConcurrentCreate_SameSKU(t *testing.T) {
	r := New()
	var wg sync.WaitGroup
	var ok atomic.Int32

	for i := range 50 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := r.Create(context.Background(), product(fmt.Sprint(i), "MUG-0001", "Taza")); err == nil {
				ok.Add(1)
			}
			_, _, _ = r.List(context.Background(), app.ListFilter{Limit: 10})
		}()
	}
	wg.Wait()

	if ok.Load() != 1 {
		t.Fatalf("%d goroutines crearon el mismo SKU; quería exactamente 1", ok.Load())
	}
}
