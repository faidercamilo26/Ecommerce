package app

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/orbita/catalog/internal/domain"
)

// fakeRepo es un "doble de prueba" escrito a mano: implementa Repository
// y además registra cómo lo llamaron (spy). Sin librerías de mocks.
type fakeRepo struct {
	created    []domain.Product
	createErr  error
	byID       map[domain.ProductID]domain.Product
	getCalls   int
	lastFilter ListFilter
	listItems  []domain.Product
	listTotal  int
	listErr    error
}

func (f *fakeRepo) Create(_ context.Context, p domain.Product) error {
	if f.createErr != nil {
		return f.createErr
	}
	f.created = append(f.created, p)
	return nil
}

func (f *fakeRepo) GetByID(_ context.Context, id domain.ProductID) (domain.Product, error) {
	f.getCalls++
	p, ok := f.byID[id]
	if !ok {
		return domain.Product{}, domain.ErrNotFound
	}
	return p, nil
}

func (f *fakeRepo) List(_ context.Context, filter ListFilter) ([]domain.Product, int, error) {
	f.lastFilter = filter
	return f.listItems, f.listTotal, f.listErr
}

var fixedNow = time.Date(2026, 12, 8, 15, 0, 0, 0, time.UTC)

func newTestService(repo *fakeRepo) *Service {
	return NewService(repo, func() domain.ProductID { return "id-123" }, func() time.Time { return fixedNow })
}

func params() domain.NewProductParams {
	return domain.NewProductParams{SKU: "MUG-0001", Name: "Taza Nebulosa", PriceCents: 1500, Currency: "USD", Stock: 3}
}

func TestCreateProduct(t *testing.T) {
	repo := &fakeRepo{}
	svc := newTestService(repo)

	p, err := svc.CreateProduct(context.Background(), params())
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if p.ID != "id-123" || !p.CreatedAt.Equal(fixedNow) || p.Name != "Taza Nebulosa" {
		t.Fatalf("producto inesperado: %+v", p)
	}
	if len(repo.created) != 1 || repo.created[0] != p {
		t.Fatalf("debe guardar exactamente el producto devuelto; repo.created = %+v", repo.created)
	}
}

func TestCreateProduct_ValidationDoesNotHitRepo(t *testing.T) {
	repo := &fakeRepo{}
	bad := params()
	bad.PriceCents = 0

	_, err := newTestService(repo).CreateProduct(context.Background(), bad)
	if !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("err = %v, quería ErrValidation", err)
	}
	var vErr *domain.ValidationError
	if !errors.As(err, &vErr) {
		t.Fatalf("no se debe perder el *ValidationError al envolver: %T", err)
	}
	if len(repo.created) != 0 {
		t.Fatal("un producto inválido no debe llegar al repositorio")
	}
}

func TestCreateProduct_DuplicateSKU(t *testing.T) {
	repo := &fakeRepo{createErr: domain.ErrSKUAlreadyExists}
	_, err := newTestService(repo).CreateProduct(context.Background(), params())
	if !errors.Is(err, domain.ErrSKUAlreadyExists) {
		t.Fatalf("err = %v, quería ErrSKUAlreadyExists", err)
	}
}

func TestGetProduct(t *testing.T) {
	stored := domain.Product{ID: "abc", SKU: "MUG-0001"}
	repo := &fakeRepo{byID: map[domain.ProductID]domain.Product{"abc": stored}}
	svc := newTestService(repo)

	got, err := svc.GetProduct(context.Background(), "abc")
	if err != nil || got != stored {
		t.Fatalf("got (%+v, %v)", got, err)
	}

	if _, err := svc.GetProduct(context.Background(), "nope"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("err = %v, quería ErrNotFound", err)
	}

	calls := repo.getCalls
	if _, err := svc.GetProduct(context.Background(), ""); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("id vacío: err = %v", err)
	}
	if repo.getCalls != calls {
		t.Fatal("con id vacío no se debe consultar el repositorio")
	}
}

func TestListProducts_Normalization(t *testing.T) {
	tests := []struct {
		name string
		in   ListFilter
		want ListFilter
	}{
		{"defaults", ListFilter{}, ListFilter{Limit: DefaultLimit}},
		{"limit negativo", ListFilter{Limit: -5}, ListFilter{Limit: DefaultLimit}},
		{"limit enorme", ListFilter{Limit: 5000}, ListFilter{Limit: MaxLimit}},
		{"limit exacto", ListFilter{Limit: MaxLimit}, ListFilter{Limit: MaxLimit}},
		{"offset negativo", ListFilter{Limit: 10, Offset: -1}, ListFilter{Limit: 10}},
		{"query con espacios", ListFilter{Query: "  taza ", Limit: 5, Offset: 10}, ListFilter{Query: "taza", Limit: 5, Offset: 10}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeRepo{}
			page, err := newTestService(repo).ListProducts(context.Background(), tt.in)
			if err != nil {
				t.Fatalf("err = %v", err)
			}
			if repo.lastFilter != tt.want {
				t.Fatalf("filtro al repo = %+v, quería %+v", repo.lastFilter, tt.want)
			}
			if page.Limit != tt.want.Limit || page.Offset != tt.want.Offset {
				t.Fatalf("page limit/offset = %d/%d", page.Limit, page.Offset)
			}
			if page.Items == nil {
				t.Fatal("Items no debe ser nil")
			}
		})
	}
}

func TestListProducts_PassesThroughResults(t *testing.T) {
	items := []domain.Product{{ID: "a"}, {ID: "b"}}
	repo := &fakeRepo{listItems: items, listTotal: 42}
	page, err := newTestService(repo).ListProducts(context.Background(), ListFilter{Limit: 2})
	if err != nil || len(page.Items) != 2 || page.Total != 42 {
		t.Fatalf("got (%+v, %v)", page, err)
	}

	boom := errors.New("db down")
	repo = &fakeRepo{listErr: boom}
	if _, err := newTestService(repo).ListProducts(context.Background(), ListFilter{}); !errors.Is(err, boom) {
		t.Fatalf("debe propagar el error del repo, got %v", err)
	}
}
