package web

import (
	"context"
	"github.com/labstack/echo/v4"
	"github.com/w-brunette/ptag/src/tags/api"
	"net/http/httptest"
	"testing"
)

type profileFixture struct {
	api.Service
	profile api.Profile
}

func (s profileFixture) Read(context.Context, string) (api.Profile, error) { return s.profile, nil }

// Exercises routing and profile rendering only. No database, network or production traffic.
func BenchmarkProfileHTTP(b *testing.B) {
	photo := make([]byte, 150*1024)
	copy(photo, []byte{0xff, 0xd8, 0xff})
	e := echo.New()
	Register(e, profileFixture{profile: api.Profile{Description: "Mochila", Photo: photo}})
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			w := httptest.NewRecorder()
			e.ServeHTTP(w, httptest.NewRequest("GET", "/t/11111111-1111-4111-8111-111111111111", nil))
			if w.Code != 200 || w.Body.Len() < len(photo) {
				b.Error("perfil incompleto")
				return
			}
		}
	})
}
