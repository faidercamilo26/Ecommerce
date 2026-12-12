package katas

import (
	"errors"
	"slices"
	"strconv"
	"testing"
)

func TestFilter(t *testing.T) {
	in := []int{1, 2, 3, 4, 5, 6}
	got := Filter(in, func(n int) bool { return n%2 == 0 })
	if !slices.Equal(got, []int{2, 4, 6}) {
		t.Fatalf("got %v", got)
	}
	if !slices.Equal(in, []int{1, 2, 3, 4, 5, 6}) {
		t.Fatalf("Filter modificó la entrada: %v", in)
	}

	none := Filter(in, func(int) bool { return false })
	if none == nil || len(none) != 0 {
		t.Fatalf("sin coincidencias debe ser []int{} (no nil), got %#v", none)
	}
}

func TestMap(t *testing.T) {
	got := Map([]int{1, 2, 3}, strconv.Itoa)
	if !slices.Equal(got, []string{"1", "2", "3"}) {
		t.Fatalf("got %v", got)
	}
	if got := Map([]int{}, strconv.Itoa); got == nil || len(got) != 0 {
		t.Fatalf("entrada vacía debe dar slice vacío no nil, got %#v", got)
	}
}

func TestReduce(t *testing.T) {
	sum := Reduce([]int{1, 2, 3}, 0, func(acc, x int) int { return acc + x })
	if sum != 6 {
		t.Fatalf("sum = %d", sum)
	}
	joined := Reduce([]string{"a", "b"}, ">", func(acc, s string) string { return acc + s })
	if joined != ">ab" {
		t.Fatalf("joined = %q", joined)
	}
}

func TestGroupBy(t *testing.T) {
	words := []string{"uva", "pera", "kiwi", "mango", "sandía", "piña"}
	got := GroupBy(words, func(s string) int { return len([]rune(s)) })
	want := map[int][]string{3: {"uva"}, 4: {"pera", "kiwi", "piña"}, 5: {"mango"}, 6: {"sandía"}}
	if len(got) != len(want) {
		t.Fatalf("got %v, quería %v", got, want)
	}
	for k, v := range want {
		if !slices.Equal(got[k], v) {
			t.Errorf("grupo %d = %v, quería %v (¿conservaste el orden?)", k, got[k], v)
		}
	}
}

func TestCartTotal(t *testing.T) {
	items := []LineItem{
		{SKU: "TSH-0001", Price: mustMoney(t, 2500, "USD"), Qty: 2},
		{SKU: "MUG-0001", Price: mustMoney(t, 1299, "USD"), Qty: 1},
	}
	got, err := CartTotal(items, "USD")
	if err != nil || got.Cents() != 6299 || got.Currency() != "USD" {
		t.Fatalf("got (%+v, %v), quería 6299 USD", got, err)
	}

	empty, err := CartTotal(nil, "COP")
	if err != nil || !empty.IsZero() || empty.Currency() != "COP" {
		t.Fatalf("vacío: got (%+v, %v), quería 0 COP", empty, err)
	}

	if _, err := CartTotal(nil, "pesos"); !errors.Is(err, ErrInvalidCurrency) {
		t.Fatalf("moneda inválida: err = %v", err)
	}

	mixed := append(items, LineItem{SKU: "CAP-0001", Price: mustMoney(t, 100, "COP"), Qty: 1})
	if _, err := CartTotal(mixed, "USD"); !errors.Is(err, ErrCurrencyMismatch) {
		t.Fatalf("mezcla de monedas: err = %v", err)
	}
}

// Un error en una línea del MEDIO no puede "tragarse" en silencio:
// el carrito NO vale 0, es inválido.
func TestCartTotal_ErrorInTheMiddleIsNotSwallowed(t *testing.T) {
	items := []LineItem{
		{SKU: "TSH-0001", Price: mustMoney(t, 2500, "USD"), Qty: 2},
		{SKU: "MUG-0001", Price: mustMoney(t, 1299, "USD"), Qty: -1},
		{SKU: "CAP-0001", Price: mustMoney(t, 700, "USD"), Qty: 1},
	}
	got, err := CartTotal(items, "USD")
	if !errors.Is(err, ErrNegativeAmount) {
		t.Fatalf("got (%q, %v), quería un error que envuelva ErrNegativeAmount", got, err)
	}
}
