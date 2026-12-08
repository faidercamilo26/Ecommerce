package katas

import (
	"errors"
	"testing"
)

func TestValidationErrorMessage(t *testing.T) {
	var err error = &ValidationError{Field: "sku", Message: "bad format"}
	if got, want := err.Error(), "validation failed on sku: bad format"; got != want {
		t.Fatalf("Error() = %q, quería %q", got, want)
	}
}

func TestValidateSKU(t *testing.T) {
	valid := []string{"TSH-0001", "MUG-1234", "ABC-9999"}
	for _, sku := range valid {
		if err := ValidateSKU(sku); err != nil {
			t.Errorf("ValidateSKU(%q) = %v, quería nil", sku, err)
		}
	}

	invalid := []string{"", "tsh-0001", "TSH0001", "TSH-001", "TSH-00011", "TS-0001", "TSH_0001", "TSH-00A1", "ÑAÑ-0001", "TSH-0001 "}
	for _, sku := range invalid {
		err := ValidateSKU(sku)
		var vErr *ValidationError
		if !errors.As(err, &vErr) {
			t.Errorf("ValidateSKU(%q) = %v, quería un *ValidationError", sku, err)
			continue
		}
		if vErr.Field != "sku" || vErr.Message == "" {
			t.Errorf("ValidateSKU(%q): ValidationError = %+v, quería Field \"sku\" y un Message", sku, vErr)
		}
	}
}

func TestFindStock(t *testing.T) {
	stock := map[string]int{"TSH-0001": 5, "MUG-0002": 0}

	if n, err := FindStock(stock, "TSH-0001"); err != nil || n != 5 {
		t.Fatalf("FindStock existente = (%d, %v), quería (5, nil)", n, err)
	}
	if n, err := FindStock(stock, "MUG-0002"); err != nil || n != 0 {
		t.Fatalf("stock 0 también existe: got (%d, %v)", n, err)
	}

	_, err := FindStock(stock, "XXX-0000")
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("err = %v, quería envolver ErrNotFound", err)
	}
	if want := `find stock "XXX-0000": not found`; err.Error() != want {
		t.Fatalf("mensaje = %q, quería %q", err.Error(), want)
	}

	if _, err := FindStock(nil, "TSH-0001"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("mapa nil: err = %v, quería ErrNotFound", err)
	}
}
