// Package domain holds the rules shared by manual receipts and Pix confirmations.
package domain

import (
	"errors"
	"regexp"
	"strconv"
	"strings"
	"time"
	_ "time/tzdata"
	"unicode/utf8"
)

var ErrInvalid = errors.New("confira os dados informados")

var amountPattern = regexp.MustCompile(`^[0-9]{1,7}([.,][0-9]{1,2})?$`)

func Cents(raw string) (int64, error) {
	if !amountPattern.MatchString(raw) {
		return 0, ErrInvalid
	}
	reais, decimal, _ := strings.Cut(strings.ReplaceAll(raw, ",", "."), ".")
	n, err := strconv.ParseInt(reais+(decimal + "00")[:2], 10, 64)
	if err != nil || n <= 0 {
		return 0, ErrInvalid
	}
	return n, nil
}

var saoPaulo = func() *time.Location {
	zone, err := time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		panic(err)
	}
	return zone
}()

type Payment struct {
	AmountCents               int64
	Method, Reference, PaidOn string
}

func NewPayment(amount int64, method, ref, date string, now time.Time) (Payment, error) {
	if amount < 1 || amount > 999999999 {
		return Payment{}, ErrInvalid
	}
	today := now.In(saoPaulo).Format(time.DateOnly)
	ref = strings.TrimSpace(ref)
	if ref == "" || !utf8.ValidString(ref) || utf8.RuneCountInString(ref) > 100 || strings.ContainsAny(ref, "\x00\n\r") {
		return Payment{}, ErrInvalid
	}
	switch method {
	case "Pix", "Transferência", "Dinheiro", "Outro":
	default:
		return Payment{}, ErrInvalid
	}
	if _, err := time.Parse(time.DateOnly, date); err != nil || date > today || date < "2000-01-01" {
		return Payment{}, ErrInvalid
	}

	return Payment{AmountCents: amount, Method: method, Reference: ref, PaidOn: date}, nil
}
