package katas

import (
	"errors"
	"strings"
	"testing"
)

func TestPercentageDiscount(t *testing.T) {
	price := mustMoney(t, 999, "USD")
	tests := []struct {
		percent int
		want    int64
		wantErr error
	}{
		{0, 999, nil},
		{15, 850, nil}, // descuento 149.85 → 149
		{50, 500, nil}, // descuento 499.5 → 499
		{100, 0, nil},
		{-1, 0, ErrInvalidDiscount},
		{101, 0, ErrInvalidDiscount},
	}
	for _, tt := range tests {
		got, err := PercentageDiscount{Percent: tt.percent}.Apply(price)
		if !errors.Is(err, tt.wantErr) {
			t.Fatalf("%d%%: err = %v, quería %v", tt.percent, err, tt.wantErr)
		}
		if tt.wantErr == nil && (got.Cents() != tt.want || got.Currency() != "USD") {
			t.Errorf("%d%%: got %+v, quería %d USD", tt.percent, got, tt.want)
		}
	}
	if got := (PercentageDiscount{Percent: 15}).Name(); got != "15% off" {
		t.Errorf("Name() = %q, quería %q", got, "15% off")
	}
}

func TestFixedDiscount(t *testing.T) {
	price := mustMoney(t, 1000, "USD")

	got, err := FixedDiscount{Amount: mustMoney(t, 300, "USD")}.Apply(price)
	if err != nil || got.Cents() != 700 {
		t.Fatalf("got (%+v, %v), quería 700 USD", got, err)
	}

	got, err = FixedDiscount{Amount: mustMoney(t, 5000, "USD")}.Apply(price)
	if err != nil || got.Cents() != 0 || got.Currency() != "USD" {
		t.Fatalf("descuento mayor al precio: got (%+v, %v), quería 0 USD", got, err)
	}

	_, err = FixedDiscount{Amount: mustMoney(t, 100, "COP")}.Apply(price)
	if !errors.Is(err, ErrCurrencyMismatch) {
		t.Fatalf("err = %v, quería ErrCurrencyMismatch", err)
	}

	if got := (FixedDiscount{Amount: mustMoney(t, 500, "USD")}).Name(); got != "USD 5.00 off" {
		t.Errorf("Name() = %q, quería %q", got, "USD 5.00 off")
	}
}

func TestApplyAll(t *testing.T) {
	price := mustMoney(t, 10000, "USD")

	got, err := ApplyAll(price)
	if err != nil || got != price {
		t.Fatalf("sin descuentos: got (%+v, %v)", got, err)
	}

	// 10000 -10% = 9000, -USD 10 = 8000, -50% = 4000
	got, err = ApplyAll(price,
		PercentageDiscount{Percent: 10},
		FixedDiscount{Amount: mustMoney(t, 1000, "USD")},
		PercentageDiscount{Percent: 50},
	)
	if err != nil || got.Cents() != 4000 {
		t.Fatalf("encadenados: got (%+v, %v), quería 4000", got, err)
	}

	// el orden importa: -USD 10 primero y luego -10% = 8100
	list := []Discount{FixedDiscount{Amount: mustMoney(t, 1000, "USD")}, PercentageDiscount{Percent: 10}}
	got, err = ApplyAll(price, list...)
	if err != nil || got.Cents() != 8100 {
		t.Fatalf("orden: got (%+v, %v), quería 8100", got, err)
	}

	_, err = ApplyAll(price, PercentageDiscount{Percent: 10}, PercentageDiscount{Percent: 150})
	if !errors.Is(err, ErrInvalidDiscount) {
		t.Fatalf("err = %v, quería ErrInvalidDiscount", err)
	}
	if prefix := `apply "150% off": `; !strings.HasPrefix(err.Error(), prefix) {
		t.Fatalf("mensaje = %q, quería que empezara por %q", err.Error(), prefix)
	}
}
