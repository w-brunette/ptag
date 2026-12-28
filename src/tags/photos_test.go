package tags

import (
	"bytes"
	"image"
	"image/jpeg"
	"image/png"
	"math/rand/v2"
	"testing"
)

func syntheticJPEG(t testing.TB) []byte {
	t.Helper()
	img := image.NewGray(image.Rect(0, 0, 2048, 1600))
	rng := rand.New(rand.NewPCG(17, 1))
	for i := range img.Pix {
		img.Pix[i] = byte(rng.Uint64())
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, nil); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}
func TestPhotoSizes(t *testing.T) {
	data := syntheticJPEG(t)
	full, thumb, err := preparePhoto(t.Context(), data)
	if err != nil {
		t.Fatal(err)
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(full))
	if err != nil || cfg.Width > 1280 || cfg.Width <= 128 || len(full) > 150*1024 {
		t.Fatal(cfg, err)
	}
	small, _, err := image.DecodeConfig(bytes.NewReader(thumb))
	if err != nil || small.Width != 128 || small.Height != 128 {
		t.Fatal(small, err)
	}
	t.Logf("original=%d otimizada=%d miniatura=%d", len(data), len(full), len(thumb))
	if _, _, err = preparePhoto(t.Context(), data[:len(data)/2]); err == nil {
		t.Fatal("JPEG truncado")
	}
	var buf bytes.Buffer
	if err = png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 4, 4))); err != nil {
		t.Fatal(err)
	}
	_, thumb, err = preparePhoto(t.Context(), buf.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	if _, err = png.Decode(bytes.NewReader(thumb)); err != nil {
		t.Fatal(err)
	}
}
func BenchmarkPhotoUpload(b *testing.B) {
	data := syntheticJPEG(b)
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			if _, _, err := preparePhoto(b.Context(), data); err != nil {
				b.Error(err)
				return
			}
		}
	})
}
