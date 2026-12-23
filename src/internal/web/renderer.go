package web

import (
	"embed"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"io/fs"
	"net/http"
	"strings"
	"time"

	"github.com/labstack/echo/v4"
	admin "github.com/w-brunette/ptag/src/internal/admin/api"
	"github.com/w-brunette/ptag/src/internal/web/views"
	tags "github.com/w-brunette/ptag/src/tags/api"
)

//go:embed templates
var templates embed.FS

type screen struct {
	Layout, Active, Class, Script string
}

var screens = map[string]screen{
	"public/home":           {Layout: "public", Script: "htmx.min.js"},
	"public/profile":        {Layout: "public"},
	"public/contact-result": {Layout: "public"},
	"public/unavailable":    {Layout: "public"},
	"public/editor":         {Layout: "public", Script: "editor.js?v=phone1"},
	"public/retention":      {Layout: "customer"},
	"auth/request":          {Layout: "customer"},
	"auth/limit":            {Layout: "customer"},
	"auth/sent":             {Layout: "customer"},
	"auth/signup":           {Layout: "customer"},
	"auth/issue":            {Layout: "customer"},
	"auth/login":            {Layout: "customer", Script: "login.js"},
	"customer/dashboard":    {Layout: "customer", Active: "dashboard", Class: "inventory"},
	"customer/subscription": {Layout: "customer", Active: "subscription", Class: "subscription", Script: "pix.js"},
	"tags/list":             {Layout: "customer", Active: "tags", Class: "inventory", Script: "inventory.js?v=dashboard1"},
	"tags/inventory":        {Layout: "customer", Active: "tags", Class: "inventory", Script: "inventory.js?v=dashboard1"},
	"tags/detail":           {Layout: "customer", Active: "tags", Script: "tag-tabs.js"},
	"tags/snapshot":         {Layout: "customer", Active: "tags"},
	"tags/loans":            {Layout: "customer", Active: "tags"},
	"tags/editor":           {Layout: "public", Active: "tags", Script: "editor.js?v=phone1"},
	"admin/dashboard":       {Layout: "admin", Active: "overview"},
	"admin/customers":       {Layout: "admin", Active: "clientes"},
	"admin/customer-detail": {Layout: "admin", Active: "clientes"},
	"admin/orders":          {Layout: "admin", Active: "assinaturas"},
	"admin/trials":          {Layout: "admin", Active: "testes"},
	"admin/receipts":        {Layout: "admin", Active: "recebimentos"},
	"admin/payments":        {Layout: "admin", Active: "pagamentos"},
	"admin/error":           {Layout: "admin"},
}

type pageData struct {
	screen
	views.Session
	Title                  string
	Admin, Workspace, Home bool
	Data                   any
}

func newPage(name string, s screen, session views.Session, data any) pageData {
	p := pageData{screen: s, Session: session, Data: data, Title: "Identificação digital",
		Admin: s.Layout == "admin", Workspace: s.Active != "" || s.Layout == "admin", Home: name == "public/home"}
	switch {
	case p.Admin:
		p.Title = "Administração"
	case name == "public/retention":
		p.Title = "Política de retenção de dados"
	case name == "customer/subscription":
		p.Title = "Meu plano"
	case p.Workspace:
		p.Title = "Área do cliente"
	}
	if profile, ok := data.(views.Profile); ok && profile.ReadingID != "" {
		p.Script = "contact.js"
	}
	return p
}

type renderer struct {
	pages     map[string]*template.Template
	fragments *template.Template
}

// A relative path is the template name, so admin/dashboard and customer/dashboard
// can coexist. Bind the two layout slots once, before serving any requests.
func newRenderer(files fs.FS) (*renderer, error) {
	all := template.New("").Funcs(functions())
	paths, err := fs.Glob(files, "templates/*/*.html")
	if err != nil {
		return nil, err
	}
	for _, path := range paths {
		src, err := fs.ReadFile(files, path)
		if err != nil {
			return nil, err
		}
		name := strings.TrimSuffix(strings.TrimPrefix(path, "templates/"), ".html")
		if _, err = all.New(name).Parse(strings.TrimSpace(string(src))); err != nil {
			return nil, err
		}
	}
	r := &renderer{fragments: all, pages: make(map[string]*template.Template, len(screens))}
	for name, s := range screens {
		page, err := all.Clone()
		if err != nil {
			return nil, err
		}
		for slot, path := range map[string]string{"layout": "layouts/" + s.Layout, "content": name} {
			source := page.Lookup(path)
			if source == nil {
				return nil, fmt.Errorf("template ausente: %s", path)
			}
			if _, err = page.AddParseTree(slot, source.Tree); err != nil {
				return nil, err
			}
		}
		r.pages[name] = page
	}
	return r, nil
}

var pages = func() *renderer {
	r, err := newRenderer(templates)
	if err != nil {
		panic(err)
	}
	return r
}()

func (r *renderer) Render(w io.Writer, name string, data any, c echo.Context) error {
	return r.execute(w, name, data, views.SessionFor(c.Get("customer")))
}

func (r *renderer) execute(w io.Writer, name string, data any, session views.Session) error {
	if name == "public/journey" {
		return r.fragments.ExecuteTemplate(w, name, data)
	}
	page, ok := r.pages[name]
	if !ok {
		return fmt.Errorf("página desconhecida: %s", name)
	}
	return page.ExecuteTemplate(w, "layouts/base", newPage(name, screens[name], session, data))
}

func functions() template.FuncMap {
	return template.FuncMap{
		"monthlyReadings": func() int { return tags.MonthlyReadings },
		"monthly":         func() int64 { return admin.Monthly },
		"annual":          func() int64 { return admin.Annual },
		"savings":         func() int64 { return admin.Monthly*12 - admin.Annual },
		"tagModels":       func() []views.TagModel { return views.TagModels },
		"modelLabel":      views.ModelLabel,
		"supportsLoans":   views.SupportsLoans,
		"brl":             admin.BRL,
		"loanTime":        func(t time.Time) string { return t.In(views.SaoPaulo).Format("02/01/2006 15:04") },
		"localDate":       func(t time.Time) string { return t.In(views.SaoPaulo).Format("02/01/2006") },
		"localTime":       func(t time.Time) string { return t.In(views.SaoPaulo).Format("02/01/2006 às 15:04") },
		"photo":           photoURL,
		"dialNumber":      strings.NewReplacer(" ", "", "-", "", "(", "", ")", "").Replace,
		"json":            func(v any) (string, error) { b, err := json.Marshal(v); return string(b), err },
	}
}

func photoURL(data []byte) template.URL {
	if len(data) == 0 {
		return ""
	}
	kind := http.DetectContentType(data)
	if kind != "image/jpeg" && kind != "image/png" {
		return ""
	}
	return template.URL("data:" + kind + ";base64," + base64.StdEncoding.EncodeToString(data))
}
