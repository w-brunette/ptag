package domain

import (
	"testing"
	"time"
)

func TestCurrency(t *testing.T) {
	for input, want := range map[string]int64{"29,90": 2990, "29.9": 2990, "1": 100, "0,01": 1, "9999999,99": 999999999} {
		if n, err := Cents(input); err != nil || n != want {
			t.Fatal(input, n, err)
		}
	}
	for _, bad := range []string{"-1", "0", "1,234", "1.000,00", "NaN", "10e2", "10000000", ""} {
		if _, err := Cents(bad); err == nil {
			t.Fatal(bad)
		}
	}
}

func TestPaymentUsesBrazilianDate(t *testing.T) {
	now := time.Date(2026, 5, 2, 2, 59, 0, 0, time.UTC)
	if _, err := NewPayment(990, "Pix", "ABC", "2026-05-02", now); err != ErrInvalid {
		t.Fatal(err)
	}
	p, err := NewPayment(990, "Pix", " ABC ", "2026-05-01", now)
	if err != nil || p.Reference != "ABC" {
		t.Fatal(p, err)
	}
	if _, err := NewPayment(990, "Pix", "ABC", "2026-05-02", now.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
}
