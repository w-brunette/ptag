package handlers

import (
	"errors"
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/w-brunette/ptag/src/internal/web/views"
	tags "github.com/w-brunette/ptag/src/tags/api"
)

func Register(e *echo.Echo, service tags.Service) {
	e.Static("/static", "src/internal/web/static")
	e.GET("/", func(c echo.Context) error {
		c.Response().Header().Set("Vary", "HX-Request")
		q := c.QueryParams()
		data := views.Home{Step: 1}
		data.NFCUnavailable = q.Get("formato") == "nfc"
		if !data.NFCUnavailable {
			for _, model := range views.TagModels {
				if model.ID == q.Get("modelo") {
					data.Model = model.ID
					data.Step = 2
					break
				}
			}
		}
		name := "public/home"
		if c.Request().Header.Get("HX-Request") == "true" && c.Request().Header.Get("HX-History-Restore-Request") != "true" {
			name = "public/journey"
		}
		return c.Render(200, name, data)
	})
	e.GET("/termos-de-uso", func(c echo.Context) error {
		return c.Render(200, "public/terms", nil)
	})
	e.GET("/politica-de-retencao", func(c echo.Context) error {
		return c.Render(200, "public/retention", nil)
	})
	e.GET("/cadastro", func(c echo.Context) error {
		c.Response().Header().Set("Cache-Control", "no-store")
		return c.Render(http.StatusOK, "public/editor", views.Editor{Model: c.QueryParam("modelo")})
	})
	e.POST("/t/:id/mensagem", contact(service))
	e.GET("/t/:id", func(c echo.Context) error {
		c.Response().Header().Set("Cache-Control", "no-store")
		c.Response().Header().Set("Referrer-Policy", "no-referrer")
		p, err := service.Read(c.Request().Context(), c.Param("id"))
		if errors.Is(err, tags.ErrUnavailable) {
			return c.Render(http.StatusNotFound, "public/unavailable", nil)
		}
		if err != nil {
			return err
		}
		if p.ReadingID != "" {
			c.Response().Header().Set("Permissions-Policy", "camera=(), microphone=(), geolocation=(self)")
			c.Response().Header().Set("Referrer-Policy", "strict-origin")
		}
		return c.Render(200, "public/profile", views.Profile{Profile: p})
	})
}
