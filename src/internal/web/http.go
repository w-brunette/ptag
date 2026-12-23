package web

import (
	"bytes"
	"embed"
	"encoding/json"
	"errors"
	"html/template"
	"net/http"
	"strings"
	"time"

	"github.com/labstack/echo/v4"
	access "github.com/w-brunette/ptag/src/internal/access/api"
	admin "github.com/w-brunette/ptag/src/internal/admin/api"
	tags "github.com/w-brunette/ptag/src/tags/api"
)

//go:embed *.html
var templates embed.FS

type tagModel struct{ ID, Label, Description string }

var tagModels = []tagModel{
	{"produto", "Produto ou equipamento", "Compartilhe dados e acompanhe registros."},
	{"outro", "Objeto pessoal", "Identifique malas, chaves e outros itens."},
	{"pet", "Meu pet", "Facilite o contato com você."},
}

func modelLabel(id string) string {
	for _, model := range tagModels {
		if model.ID == id {
			return model.Label
		}
	}
	return "Personalizado"
}

var page = template.Must(template.New("").Funcs(template.FuncMap{
	"monthlyReadings": func() int { return tags.MonthlyReadings },
	"monthly":         func() int64 { return admin.Monthly },
	"annual":          func() int64 { return admin.Annual },
	"savings":         func() int64 { return admin.Monthly*12 - admin.Annual },
	"tagModels":       func() []tagModel { return tagModels },
	"modelLabel":      modelLabel,
	"brl":             admin.BRL,
	"loanTime":        loanTime,
	"localDate":       func(t time.Time) string { return t.In(saoPaulo).Format("02/01/2006") },
	"localTime":       func(t time.Time) string { return t.In(saoPaulo).Format("02/01/2006 às 15:04") },
	"photo":           photoURL,
	"dialNumber":      strings.NewReplacer(" ", "", "-", "", "(", "", ")", "").Replace,
	"json":            func(v any) (string, error) { b, err := json.Marshal(v); return string(b), err },
}).ParseFS(templates, "*.html"))

type view struct {
	ProtectionActive          bool
	SignedIn                  bool
	Admin                     *adminPage
	ContactResult             string
	Account                   accountView
	Home, Unavailable, Editor bool
	Model                     string
	NFCUnavailable            bool
	Step                      int
	Profile                   tags.Profile
}

func render(c echo.Context, code int, name string, data view) error {
	if customer, ok := c.Get("customer").(access.Customer); ok {
		if customer.Impersonating() {
			data.Account.ActingID = customer.ID
			data.Account.ActingEmail = customer.Email
		}
		data.Account.DisplayName = customer.DisplayName
		data.Account.TrialAvailable = customer.TrialAvailable
		data.Account.TrialPending = customer.TrialPending
		data.Account.TrialUntil = customer.TrialUntil
		data.ProtectionActive = customer.ProtectionActive
		data.SignedIn = true
	}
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
		data.NFCUnavailable = q.Get("formato") == "nfc"
		if !data.NFCUnavailable {
			for _, model := range tagModels {
				if model.ID == q.Get("modelo") {
					data.Model = model.ID
					data.Step = 2
					break
				}
			}
		}
		name := "page.html"
		if c.Request().Header.Get("HX-Request") == "true" && c.Request().Header.Get("HX-History-Restore-Request") != "true" {
			name = "journey"
		}
		return render(c, 200, name, data)
	})
	e.GET("/politica-de-retencao", func(c echo.Context) error {
		return account(c, accountView{Screen: "retention"})
	})
	e.GET("/cadastro", func(c echo.Context) error {
		c.Response().Header().Set("Cache-Control", "no-store")
		return render(c, http.StatusOK, "page.html", view{Editor: true, Model: c.QueryParam("modelo")})
	})
	e.POST("/t/:id/mensagem", contact(service))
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
		if p.ReadingID != "" {
			c.Response().Header().Set("Permissions-Policy", "camera=(), microphone=(), geolocation=(self)")
			c.Response().Header().Set("Referrer-Policy", "strict-origin")
		}
		return render(c, 200, "page.html", view{Profile: p})
	})
}
