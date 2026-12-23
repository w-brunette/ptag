package handlers

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/labstack/echo/v4"
	"github.com/w-brunette/ptag/src/internal/web/views"
	tags "github.com/w-brunette/ptag/src/tags/api"
)

func contact(service tags.Service) echo.HandlerFunc {
	return func(c echo.Context) error {
		c.Response().Header().Set("Cache-Control", "no-store")
		reply := func(status int, msg string) error {
			return c.Render(status, "public/contact-result", views.ContactResult{Message: msg})
		}
		req := c.Request()
		req.Body = http.MaxBytesReader(c.Response(), req.Body, 16<<10)
		if err := req.ParseForm(); err != nil {
			return echo.ErrBadRequest
		}
		form := req.PostForm
		var lat, lon *float64
		if form.Get("compartilhar") == "sim" {
			a, e1 := strconv.ParseFloat(form.Get("latitude"), 64)
			b, e2 := strconv.ParseFloat(form.Get("longitude"), 64)
			if e1 != nil || e2 != nil {
				return reply(400, "Localização inválida. Volte e envie a mensagem sem a localização.")
			}
			lat, lon = &a, &b
		}
		err := service.Contact(req.Context(), strings.ToLower(c.Param("id")), form.Get("leitura"), form.Get("mensagem"), lat, lon)
		switch {
		case errors.Is(err, tags.ErrInvalid):
			return reply(400, "Confira a localização e a mensagem de até 1.000 caracteres.")
		case errors.Is(err, tags.ErrConflict):
			return reply(409, "Você já enviou uma mensagem nesta leitura.")
		case errors.Is(err, tags.ErrUnavailable):
			return reply(410, "Esta leitura não aceita mais mensagens. Leia o QR Code novamente.")
		case err != nil:
			return err
		}
		return reply(200, "Mensagem enviada. Somente o responsável pela tag pode consultá-la.")
	}
}
