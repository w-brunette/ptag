// Package pix builds static Pix BR Codes for manual reconciliation.
package pix

import (
	"fmt"
	"regexp"
	"strings"
)

type Recipient struct{ Key, Name, City string }

func (r Recipient) Enabled() bool         { return r.Key != "" }
func (r Recipient) RecipientName() string { return r.Name }

var keyPattern = regexp.MustCompile(`^([0-9]{11}|[0-9]{14}|\+[1-9][0-9]{1,14}|[a-z0-9._+%-]+@[a-z0-9.-]+\.[a-z]{2,}|[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12})$`)
var textPattern = regexp.MustCompile(`^[A-Z0-9][A-Z0-9 .-]*$`)

func New(key, name, city string) (Recipient, error) {
	r := Recipient{strings.TrimSpace(key), strings.ToUpper(strings.TrimSpace(name)), strings.ToUpper(strings.TrimSpace(city))}
	if r == (Recipient{}) {
		return r, nil
	}
	if len(r.Key) > 77 || !keyPattern.MatchString(r.Key) || len(r.Name) > 25 || !textPattern.MatchString(r.Name) || len(r.City) > 15 || !textPattern.MatchString(r.City) {
		return Recipient{}, fmt.Errorf("confira PIX_KEY, PIX_NAME (até 25 caracteres) e PIX_CITY (até 15 caracteres), sem acentos")
	}
	return r, nil
}

func field(id, value string) string { return fmt.Sprintf("%s%02d%s", id, len(value), value) }

func (r Recipient) Payload(txid string, cents int64) string {
	merchant := field("00", "br.gov.bcb.pix") + field("01", r.Key)
	amount := fmt.Sprintf("%d.%02d", cents/100, cents%100)
	body := "000201" + field("26", merchant) + "520400005303986" + field("54", amount) + "5802BR" + field("59", r.Name) + field("60", r.City) + field("62", field("05", txid)) + "6304"
	return fmt.Sprintf("%s%04X", body, crc16(body))
}

func crc16(s string) uint16 {
	var crc uint16 = 0xffff
	for i := 0; i < len(s); i++ {
		crc ^= uint16(s[i]) << 8
		for bit := 0; bit < 8; bit++ {
			if crc&0x8000 != 0 {
				crc = crc<<1 ^ 0x1021
			} else {
				crc <<= 1
			}
		}
	}
	return crc
}
