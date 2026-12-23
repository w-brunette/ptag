package documents

import (
	"bytes"
	"testing"
)

func TestLabelSheet(t *testing.T) {
	png, err := Renderer{}.QRCode("https://ptag.example/t/11111111-1111-4111-8111-111111111111", 768)
	if err != nil {
		t.Fatal(err)
	}
	data, err := Renderer{}.LabelSheet(png, "11111111-1111-4111-8111-111111111111")
	if err != nil || !bytes.HasPrefix(data, []byte("%PDF-")) || !bytes.Contains(data, []byte("/Subtype /Image")) || !bytes.Contains(data, []byte("/Count 1")) {
		t.Fatalf("PDF inválido: %v", err)
	}
}
