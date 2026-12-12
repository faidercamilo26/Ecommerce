package katas

import "fmt"

// Genéricos: funciones que trabajan con CUALQUIER tipo T, verificadas en compilación.
// Los usaremos en el catálogo y el carrito para no repetir loops.

// TODO(M01.9a) Filter devuelve un NUEVO slice con los elementos para los que keep(x) es true.
//   - No modifiques el slice de entrada.
//   - Si nada pasa el filtro, devuelve un slice vacío NO nil ([]T{}): al serializar a JSON
//     un slice nil se vuelve `null` y uno vacío `[]` — el front lo agradecerá.
func Filter[T any](items []T, keep func(T) bool) []T {
	filtered := make([]T, 0)
	for _, item := range items {
		if keep(item) {
			filtered = append(filtered, item)
		}
	}
	return filtered
}

// TODO(M01.9b) Map transforma cada elemento de []T en U. Mismo largo que la entrada.
// Pista de rendimiento: si conoces el tamaño final, ¿cómo evitas que append re-asigne memoria?
func Map[T, U any](items []T, fn func(T) U) []U {
	result := make([]U, len(items))
	for i, item := range items {
		result[i] = fn(item)
	}
	return result
}

// TODO(M01.9c) Reduce "pliega" el slice en un solo valor empezando en initial.
//
//	Reduce([]int{1,2,3}, 0, func(acc, x int) int { return acc + x }) → 6
func Reduce[T, A any](items []T, initial A, fn func(acc A, item T) A) A {
	acc := initial
	for _, item := range items {
		acc = fn(acc, item)
	}
	return acc
}

// TODO(M01.9d) GroupBy agrupa elementos por una clave, CONSERVANDO el orden original dentro de cada grupo.
// Fíjate en la restricción `comparable`: ¿por qué la clave de un map la necesita?
func GroupBy[T any, K comparable](items []T, key func(T) K) map[K][]T {
	result := make(map[K][]T)
	for _, item := range items {
		k := key(item)
		result[k] = append(result[k], item)
	}
	return result
}

// LineItem es una línea de un carrito: un producto y cuántas unidades.
type LineItem struct {
	SKU      string
	Category string
	Price    Money
	Qty      int
}

// TODO(M01.10) CartTotal calcula el total de un carrito (Price × Qty de cada línea, sumado).
//   - Carrito vacío → vale 0 (no es un error)… pero ¿0 en qué moneda? Por eso recibe `currency`.
//   - currency inválida → ErrInvalidCurrency (reutiliza NewMoney).
//   - Si una línea tiene otra moneda, propaga el error de Add (ErrCurrencyMismatch).
//   - Reto: intenta escribirla usando tus propias Reduce/Map. ¿Queda más legible o menos?
//     (en Go la respuesta honesta muchas veces es "un for es más claro").
func CartTotal(items []LineItem, currency string) (Money, error) {
	total, err := NewMoney(0, currency)
	if err != nil {
		return Money{}, err
	}

	for _, item := range items {
		lineTotal, err := item.Price.Multiply(item.Qty)
		if err != nil {
			return Money{}, fmt.Errorf("item %q: %w", item.SKU, err)
		}
		total, err = total.Add(lineTotal)
		if err != nil {
			return Money{}, fmt.Errorf("item %q: %w", item.SKU, err)
		}
	}

	return total, nil
}
