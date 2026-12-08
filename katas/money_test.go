package katas

import (
	"errors"
	"strings"
	"testing"
)

func mustMoney(t *testing.T, cents int64, cur string) Money {
	t.Helper()
	m, err := NewMoney(cents, cur)
	if err != nil {
		t.Fatalf("NewMoney(%d, %q) error inesperado: %v", cents, cur, err)
	}
	return m
}

func TestNewMoney(t *testing.T) {
	tests := []struct {
		name    string
		cents   int64
		cur     string
		wantErr error
	}{
		{"válido USD", 1000, "USD", nil},
		{"válido cero", 0, "COP", nil},
		{"negativo", -1, "USD", ErrNegativeAmount},
		{"moneda vacía", 10, "", ErrInvalidCurrency},
		{"moneda minúsculas", 10, "usd", ErrInvalidCurrency},
		{"moneda larga", 10, "USDT", ErrInvalidCurrency},
		{"moneda con número", 10, "US1", ErrInvalidCurrency},
		{"moneda con tilde", 10, "ÑAÑ", ErrInvalidCurrency},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m, err := NewMoney(tt.cents, tt.cur)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, quería %v", err, tt.wantErr)
			}
			if tt.wantErr == nil && (m.Cents() != tt.cents || m.Currency() != tt.cur) {
				t.Fatalf("got %+v", m)
			}
		})
	}
}

func TestMoneyAdd(t *testing.T) {
	a := mustMoney(t, 1050, "USD")
	b := mustMoney(t, 250, "USD")

	sum, err := a.Add(b)
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if sum.Cents() != 1300 || sum.Currency() != "USD" {
		t.Fatalf("sum = %+v, quería 1300 USD", sum)
	}
	if a.Cents() != 1050 {
		t.Fatalf("Add no debe modificar el receptor")
	}

	_, err = a.Add(mustMoney(t, 1, "COP"))
	if !errors.Is(err, ErrCurrencyMismatch) {
		t.Fatalf("err = %v, quería envolver ErrCurrencyMismatch", err)
	}
	if !strings.Contains(err.Error(), "USD") || !strings.Contains(err.Error(), "COP") {
		t.Fatalf("el mensaje %q debe mencionar ambas monedas", err.Error())
	}
}

func TestMoneyMultiply(t *testing.T) {
	m := mustMoney(t, 1999, "USD")
	tests := []struct {
		qty     int
		want    int64
		wantErr error
	}{
		{3, 5997, nil},
		{1, 1999, nil},
		{0, 0, nil},
		{-2, 0, ErrNegativeAmount},
	}
	for _, tt := range tests {
		got, err := m.Multiply(tt.qty)
		if !errors.Is(err, tt.wantErr) {
			t.Fatalf("Multiply(%d) err = %v, quería %v", tt.qty, err, tt.wantErr)
		}
		if tt.wantErr == nil && (got.Cents() != tt.want || got.Currency() != "USD") {
			t.Fatalf("Multiply(%d) = %+v, quería %d USD", tt.qty, got, tt.want)
		}
	}
}

func TestMoneyString(t *testing.T) {
	tests := []struct {
		cents int64
		cur   string
		want  string
	}{
		{1205, "USD", "USD 12.05"},
		{5, "USD", "USD 0.05"},
		{0, "USD", "USD 0.00"},
		{150000, "COP", "COP 1500.00"},
		{100, "EUR", "EUR 1.00"},
	}
	for _, tt := range tests {
		if got := mustMoney(t, tt.cents, tt.cur).String(); got != tt.want {
			t.Errorf("String() = %q, quería %q", got, tt.want)
		}
	}
}
