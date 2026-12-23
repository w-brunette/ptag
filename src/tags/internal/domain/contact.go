package domain

import (
	"math"
	"strings"
	"unicode/utf8"
)

const MonthlyMessages = 12

func Message(body string, lat, lon *float64) (string, error) {
	body = strings.TrimSpace(body)
	if body == "" || !utf8.ValidString(body) || utf8.RuneCountInString(body) > 1000 || strings.ContainsRune(body, 0) {
		return "", ErrInvalid
	}
	if (lat == nil) != (lon == nil) || lat != nil && (math.IsNaN(*lat) || math.IsNaN(*lon) || math.Abs(*lat) > 90 || math.Abs(*lon) > 180) {
		return "", ErrInvalid
	}
	return body, nil
}
