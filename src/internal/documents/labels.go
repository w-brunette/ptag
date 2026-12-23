// Package documents renders QR images and printable label sheets.
package documents

import (
	"bytes"

	"github.com/go-pdf/fpdf"
	qrcode "github.com/skip2/go-qrcode"
)

type Renderer struct{}

func (Renderer) QRCode(content string, size int) ([]byte, error) {
	return qrcode.Encode(content, qrcode.Medium, size)
}

// LabelSheet repeats the same QR, including its quiet zone, on one A4 page.
func (Renderer) LabelSheet(png []byte, id string) ([]byte, error) {
	pdf := fpdf.New("P", "mm", "A4", "")
	pdf.SetAutoPageBreak(false, 0)
	pdf.AddPage()
	pdf.SetTitle("PTAG | Etiquetas para imprimir", false)
	pdf.SetTextColor(11, 77, 69)
	pdf.SetFont("Helvetica", "B", 15)
	pdf.Text(15, 14, "PTAG   /   "+id[:8])
	pdf.SetFont("Helvetica", "", 10)
	pdf.Text(15, 21, "12 etiquetas do mesmo QR Code. Imprima em escala de 100% e teste a leitura antes de recortar.")
	opt := fpdf.ImageOptions{ImageType: "PNG"}
	pdf.RegisterImageOptionsReader("tag", opt, bytes.NewReader(png))
	pdf.SetDrawColor(170, 188, 182)
	pdf.SetFont("Helvetica", "B", 10)
	for i := 0; i < 12; i++ {
		x, y := 15+60*float64(i%3), 28+62*float64(i/3)
		pdf.Rect(x, y, 60, 62, "D")
		pdf.ImageOptions("tag", x+7, y+3, 46, 46, false, opt, 0, "")
		pdf.SetXY(x, y+49)
		pdf.CellFormat(60, 7, "PTAG   |   Leia o QR Code", "", 0, "C", false, 0, "")
	}
	var buf bytes.Buffer
	err := pdf.Output(&buf)
	return buf.Bytes(), err
}
