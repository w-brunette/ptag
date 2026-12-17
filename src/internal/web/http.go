package web

import (
	"bytes"
	"embed"
	"encoding/json"
	"errors"
	"html/template"
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/w-brunette/ptag/src/internal/tags"
)

//go:embed *.html
var templates embed.FS
var page = template.Must(template.New("").Funcs(template.FuncMap{"photo": photoURL, "json": func(v any) (string, error) { b, err := json.Marshal(v); return string(b), err }}).ParseFS(templates, "*.html"))

type view struct {
	Account                   accountView
	Home, Unavailable, Editor bool
	Model, Format             string
	Step                      int
	Profile                   tags.Profile
}

func render(c echo.Context, code int, name string, data view) error {
	var b bytes.Buffer
	if err := page.ExecuteTemplate(&b, name, data); err != nil {
		return err
	}
	return c.HTMLBlob(code, b.Bytes())
}

func Register(e *echo.Echo, service tags.Service) {
	e.Static("/static", "src/internal/web/static")
	e.GET("/", func(c echo.Context) error {
		c.Response().Header().Set("Vary", "HX-Request")
		q := c.QueryParams()
		data := view{Home: true, Step: 1}
		switch q.Get("modelo") {
		case "pet", "produto", "outro":
			data.Model = q.Get("modelo")
			data.Step = 2
			switch q.Get("formato") {
			case "nfc", "qr":
				data.Format = q.Get("formato")
				data.Step = 3
			}
		}
		name := "page.html"
		if c.Request().Header.Get("HX-Request") == "true" && c.Request().Header.Get("HX-History-Restore-Request") != "true" {
			name = "journey"
		}
		return render(c, 200, name, data)
	})
	e.GET("/cadastro", func(c echo.Context) error {
		c.Response().Header().Set("Cache-Control", "no-store")
		return render(c, http.StatusOK, "page.html", view{Editor: true, Model: c.QueryParam("modelo")})
	})
	e.GET("/t/:id", func(c echo.Context) error {
		c.Response().Header().Set("Cache-Control", "no-store")
		c.Response().Header().Set("Referrer-Policy", "no-referrer")
		p, err := service.Read(c.Request().Context(), c.Param("id"))
		if errors.Is(err, tags.ErrUnavailable) {
			return render(c, http.StatusNotFound, "page.html", view{Unavailable: true})
		}
		if err != nil {
			return err
		}
		return render(c, 200, "page.html", view{Profile: p})
	})
}
