// Package katas contiene los ejercicios del módulo M01 (Go esencial).
// Lee docs/cartilla/M01-go-esencial.md antes de empezar.
package katas

import (
	"errors"
	"fmt"
)

// ErrNotImplemented lo devuelven las funciones que todavía no has implementado.
// Cuando termines un TODO, esta variable ya no debería aparecer en esa función.
var ErrNotImplemented = errors.New("TODO: no implementado")

// Errores centinela (sentinel errors) del dominio del dinero.
// Los tests los comparan con errors.Is, así que debes devolverlos (o envolverlos con %w).
var (
	ErrInvalidCurrency  = errors.New("invalid currency")
	ErrNegativeAmount   = errors.New("amount must not be negative")
	ErrCurrencyMismatch = errors.New("currency mismatch")
)

// Money representa una cantidad de dinero en CENTAVOS (unidad mínima) + su moneda ISO 4217.
//
// Los campos son privados a propósito: la única forma de crear un Money es con NewMoney,
// así garantizamos que nunca exista un Money inválido (esto se llama "invariante").
type Money struct {
	cents    int64
	currency string
}

// TODO(M01.1) NewMoney crea un Money validado.
//   - currency debe tener exactamente 3 letras MAYÚSCULAS A-Z ("USD", "COP"). Si no → ErrInvalidCurrency.
//   - cents < 0 → ErrNegativeAmount.
//   - Si todo está bien, devuelve el Money y nil.
func NewMoney(cents int64, currency string) (Money, error) {
	if len(currency) != 3 {
		return Money{}, ErrInvalidCurrency
	}

	for i := range 3 {
		if currency[i] < 'A' || currency[i] > 'Z' {
			return Money{}, ErrInvalidCurrency
		}
	}

	if cents < 0 {
		return Money{}, ErrNegativeAmount
	}

	return Money{cents: cents, currency: currency}, nil
}

// Cents devuelve la cantidad en centavos.
func (m Money) Cents() int64 { return m.cents }

// Currency devuelve el código de moneda.
func (m Money) Currency() string { return m.currency }

// IsZero indica si la cantidad es 0.
func (m Money) IsZero() bool { return m.cents == 0 }

// TODO(M01.2) Add suma dos Money de la MISMA moneda.
//   - Si las monedas difieren, devuelve un error que ENVUELVA a ErrCurrencyMismatch
//     y que mencione ambas monedas en el mensaje, ej: "add USD + COP: currency mismatch".
//   - No modifica m ni other (fíjate que el receptor es por valor).
func (m Money) Add(other Money) (Money, error) {

	if m.currency != other.currency {
		return Money{}, fmt.Errorf("add %q + %q: %w", m.currency, other.currency, ErrCurrencyMismatch)
	}
	return Money{cents: m.cents + other.cents, currency: m.currency}, nil
}

// TODO(M01.3) Multiply multiplica por una cantidad de unidades (precio × cantidad).
//   - qty < 0 → ErrNegativeAmount.
//   - qty == 0 es válido y da 0 en la misma moneda.
func (m Money) Multiply(qty int) (Money, error) {

	if qty < 0 {
		return Money{}, ErrNegativeAmount
	}

	return Money{cents: m.cents * int64(qty), currency: m.currency}, nil
}

// TODO(M01.4) String implementa fmt.Stringer.
// Formato: "<MONEDA> <unidades>.<centavos con 2 dígitos>"
//
//	Money{1205, "USD"} → "USD 12.05"
//	Money{5,    "USD"} → "USD 0.05"
//	Money{150000,"COP"} → "COP 1500.00"
func (m Money) String() string {
	units := m.cents / 100
	cents := m.cents % 100
	return fmt.Sprintf("%s %d.%02d", m.currency, units, cents)
}
