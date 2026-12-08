package katas

import "errors"

// ErrInvalidDiscount se usa cuando un descuento está mal configurado.
var ErrInvalidDiscount = errors.New("invalid discount")

// Discount es una INTERFAZ: cualquier tipo con estos dos métodos "es" un Discount,
// sin declararlo explícitamente (en Go las interfaces se satisfacen implícitamente).
type Discount interface {
	// Apply recibe un precio y devuelve el precio con el descuento aplicado.
	Apply(price Money) (Money, error)
	// Name describe el descuento para mostrarlo al usuario.
	Name() string
}

// PercentageDiscount descuenta un porcentaje entero (0..100).
type PercentageDiscount struct {
	Percent int
}

// FixedDiscount descuenta una cantidad fija (ej. "USD 5.00 menos").
type FixedDiscount struct {
	Amount Money
}

// Estas líneas no generan código: hacen que el COMPILADOR verifique que ambos tipos
// implementan Discount. Si te falta un método, no compila. Patrón muy usado en Go.
var (
	_ Discount = PercentageDiscount{}
	_ Discount = FixedDiscount{}
)

// TODO(M01.8a) Apply para PercentageDiscount.
//   - Percent fuera de 0..100 → error que envuelva ErrInvalidDiscount.
//   - Redondeo: el DESCUENTO se redondea hacia abajo (a favor de la tienda).
//     USD 9.99 con 15% → descuento 149.85 centavos → 149 → precio final 850.
//   - Usa solo aritmética entera (nada de float64). Pista: (cents * percent) / 100.
func (d PercentageDiscount) Apply(price Money) (Money, error) {
	return Money{}, ErrNotImplemented
}

// TODO(M01.8b) Name devuelve por ejemplo "15% off".
func (d PercentageDiscount) Name() string {
	return ""
}

// TODO(M01.8c) Apply para FixedDiscount.
//   - Monedas distintas → error que envuelva ErrCurrencyMismatch.
//   - El precio nunca puede quedar negativo: si el descuento es mayor, el resultado es 0.
func (d FixedDiscount) Apply(price Money) (Money, error) {
	return Money{}, ErrNotImplemented
}

// TODO(M01.8d) Name devuelve por ejemplo "USD 5.00 off" (reutiliza Money.String).
func (d FixedDiscount) Name() string {
	return ""
}

// TODO(M01.8e) ApplyAll aplica los descuentos EN ORDEN, cada uno sobre el resultado del anterior.
//   - Sin descuentos → devuelve el precio original.
//   - Si alguno falla, devuelve el error envuelto con el nombre del descuento:
//     ej: `apply "150% off": <error original>` (fíjate en el %q).
//   - Nota el parámetro variádico: se llama ApplyAll(p), ApplyAll(p, d1, d2) o ApplyAll(p, lista...).
func ApplyAll(price Money, discounts ...Discount) (Money, error) {
	return Money{}, ErrNotImplemented
}
