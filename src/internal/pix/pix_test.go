package pix

import (
	"strings"
	"testing"
)

func TestStaticPix(t *testing.T) {
	if crc16("123456789") != 0x29B1 {
		t.Fatal("CRC-16/CCITT-FALSE")
	}
	if r, err := New("", "", ""); err != nil || r.Key != "" {
		t.Fatal("configuração opcional")
	}
	for _, key := range []string{"", "abc", "nome@example.org\n", "teste@example.org"} {
		if _, err := New(key, "", "CIDADE"); err == nil {
			t.Fatal("configuração incompleta")
		}
	}
	if _, err := New("abc", "PTAG", "CIDADE"); err == nil {
		t.Fatal("chave inválida")
	}
	r, err := New("teste@example.org", "Loja", "Sao Paulo")
	if err != nil {
		t.Fatal(err)
	}
	got := r.Payload("PTAG123", 990)
	if !strings.HasPrefix(got, "00020126390014br.gov.bcb.pix0117teste@example.org52040000530398654049.905802BR5904LOJA6009SAO PAULO62110507PTAG1236304") {
		t.Fatal(got)
	}
}
