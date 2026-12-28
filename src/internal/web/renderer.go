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
	model                         any // Zero value for the startup render check.
}

var screens = map[string]screen{
	"public/home":           {model: views.Home{}, Layout: "public", Script: "htmx.min.js"},
	"public/profile":        {model: views.Profile{}, Layout: "public"},
	"public/contact-result": {model: views.ContactResult{}, Layout: "public"},
	"public/unavailable":    {Layout: "public"},
	"public/editor":         {model: views.Editor{}, Layout: "public", Script: "editor.js?v=phone1"},
	"public/terms":          {Layout: "customer"},
	"public/retention":      {Layout: "customer"},
	"auth/request":          {model: views.Auth{}, Layout: "customer"},
	"auth/limit":            {model: views.Auth{}, Layout: "customer"},
	"auth/sent":             {model: views.Auth{}, Layout: "customer"},
	"auth/signup":           {model: views.Auth{}, Layout: "customer"},
	"auth/issue":            {model: views.Auth{}, Layout: "customer"},
	"auth/login":            {model: views.Auth{}, Layout: "customer", Script: "login.js"},
	"customer/inbox":        {model: views.Inbox{}, Layout: "customer", Active: "dashboard", Class: "inventory"},
	"customer/dashboard":    {model: views.Dashboard{}, Layout: "customer", Active: "dashboard", Class: "inventory"},
	"customer/subscription": {model: views.Subscription{}, Layout: "customer", Active: "subscription", Class: "subscription", Script: "pix.js"},
	"tags/list":             {model: views.TagList{}, Layout: "customer", Active: "tags", Class: "inventory", Script: "inventory.js?v=types2"},
	"tags/inventory":        {model: views.TagList{}, Layout: "customer", Active: "tags", Class: "inventory", Script: "inventory.js?v=types2"},
	"tags/detail":           {model: views.Detail{}, Layout: "customer", Active: "tags", Script: "tag-tabs.js"},
	"tags/snapshot":         {model: views.Snapshot{}, Layout: "customer", Active: "tags"},
	"tags/loans":            {model: views.Loans{}, Layout: "customer", Active: "tags"},
	"tags/editor":           {model: views.Editor{}, Layout: "public", Active: "tags", Script: "editor.js?v=phone1"},
	"admin/dashboard":       {model: views.AdminDashboard{}, Layout: "admin", Active: "overview"},
	"admin/customers":       {model: views.Customers{}, Layout: "admin", Active: "clientes"},
	"admin/customer-detail": {model: views.CustomerDetail{}, Layout: "admin", Active: "clientes"},
	"admin/orders":          {model: views.Orders{}, Layout: "admin", Active: "assinaturas"},
	"admin/trials":          {model: views.Trials{}, Layout: "admin", Active: "testes"},
	"admin/receipts":        {model: views.Receipts{}, Layout: "admin", Active: "recebimentos"},
	"admin/payments":        {model: views.Payments{}, Layout: "admin", Active: "pagamentos"},
	"admin/error":           {model: views.Alerts{}, Layout: "admin"},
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
	case name == "public/terms":
		p.Title = "Termos de Uso"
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
		// Execute each page once. html/template checks referenced components
		// and escaping contexts before rendering the model.
		if err := page.ExecuteTemplate(io.Discard, "layouts/base", newPage(name, s, views.Session{}, s.model)); err != nil {
			return nil, fmt.Errorf("página %s: %w", name, err)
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
		"shortID":         func(id string) string { return id[:min(8, len(id))] },
		"brl":             admin.BRL,
		"readingTime":     func(t time.Time) string { return t.In(views.SaoPaulo).Format("02/01/2006 15:04:05") },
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
