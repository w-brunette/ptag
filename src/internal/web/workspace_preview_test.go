package web

import (
	"strings"
	"testing"

	"github.com/w-brunette/ptag/src/internal/admin"
	"github.com/w-brunette/ptag/src/internal/web/views"
	"github.com/w-brunette/ptag/src/tags"
)

func TestWorkspaceNavigation(t *testing.T) {
	for _, tc := range []struct {
		name    string
		screen  string
		data    any
		session views.Session
		want    []string
		absent  string
	}{
		{"gratuito", "customer/subscription", views.Subscription{}, views.Session{},
			[]string{"Meu plano", "Plano gratuito", "R$ 0", "Ativo", "Sem vencimento", "Plano Proteção", "Proteção anual · R$ 59,90", `value="anual"`}, "Renovar assinatura"},
		{"plus", "customer/subscription", views.Subscription{Plan: tags.Plan{Plus: true, Active: true}, Checkout: views.Checkout{Plus: true, Enabled: true}}, views.Session{},
			[]string{"Proteção Plus anual · R$ 169,00", "Até 100 tags", "5.000 leituras", `value="anual-plus"`, "Gerar QR Code Pix do Plus"}, `value="anual"`},
		{"tags", "tags/list", views.TagList{Items: []tags.Item{{PublicID: "12345678", Model: "produto", Description: "Furadeira", Revision: 2, HasPhoto: true}}}, views.Session{SignedIn: true},
			[]string{"Minhas tags", "Retiradas", "Meu plano", `href="/minhas/12345678">QR Code`, `id="tag-filter"`, `src="/minhas/12345678/foto"`}, "Painel administrativo"},
		{"protecao", "tags/list", views.TagList{}, views.Session{SignedIn: true, ProtectionActive: true}, []string{"Minhas tags"}, `class="plan-link"`},
		{"admin", "admin/dashboard", views.AdminDashboard{Metrics: admin.Metrics{ReportedPix: 2, OpenPix: 7}}, views.Session{SignedIn: true},
			[]string{"Visão geral", "Clientes", "Pedidos Pix", "Pagamentos", `<span class="counter">2</span>`}, "Área do cliente"},
		{"login", "auth/request", views.Auth{}, views.Session{}, []string{"Entrar ou criar conta"}, "workspace-nav"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var b strings.Builder
			if err := pages.execute(&b, tc.screen, tc.data, tc.session); err != nil {
				t.Fatal(err)
			}
			html := b.String()
			header, content, _ := strings.Cut(html, "</header>")
			if strings.Contains(header, "Retiradas") {
				t.Fatal("retiradas no menu principal")
			}
			top, _, _ := strings.Cut(header, `<div class="bar`)
			if strings.Contains(top, `class="plan-link"`) != (tc.name == "tags") || strings.Contains(content, "Conhecer o plano Proteção") {
				t.Fatal("link do plano gratuito fora do cabeçalho ou exibido indevidamente")
			}
			for _, text := range tc.want {
				if !strings.Contains(html, text) {
					t.Errorf("faltou %q", text)
				}
			}
			if strings.Contains(html, tc.absent) {
				t.Errorf("opção indevida %q", tc.absent)
			}
		})
	}
}

func TestClientMetrics(t *testing.T) {
	session := views.Session{SignedIn: true, ProtectionActive: true, DisplayName: "Ana"}
	a := views.Dashboard{Subscription: views.Subscription{Session: session, Plan: tags.Plan{Active: true}}, Items: []tags.Item{
		{PublicID: "12345678", Description: "Furadeira", Model: "produto", Revision: 2, Borrower: "Rui", Overdue: true},
		{PublicID: "22345678", Description: "Megui", Model: "pet", Revision: 1},
		{PublicID: "32345678", Description: "Mochila", Model: "outro", Paused: true, Revision: 1},
		{PublicID: "42345678", Model: "pet"},
	}}
	metrics := a.TagMetrics()
	if len(metrics) != 6 {
		t.Fatal(metrics)
	}
	for i, want := range []int{4, 2, 1, 1, 1, 1} {
		if metrics[i].Count != want {
			t.Fatal(metrics)
		}
	}
	var b strings.Builder
	if err := pages.execute(&b, "customer/dashboard", a, session); err != nil {
		t.Fatal(err)
	}
	dashboard := b.String()
	b.Reset()
	list := views.TagList{Items: a.Items, Plan: a.Plan, Session: session, TagStatus: "late"}
	if err := pages.execute(&b, "tags/list", list, session); err != nil {
		t.Fatal(err)
	}
	for _, m := range metrics {
		path := "/minhas/tags"
		if m.Status != "" {
			path += "?situacao=" + m.Status
		}
		if !strings.Contains(dashboard, `href="`+path+`"`) || !strings.Contains(b.String(), `<option value="`+m.Status+`"`) {
			t.Fatal("filtro ausente", m)
		}
	}
	a.Plan.Active = false
	if len(a.TagMetrics()) != 4 {
		t.Fatal("indicadores de retirada no plano gratuito")
	}
}

func TestDashboardPendingLoans(t *testing.T) {
	a := views.Dashboard{Items: []tags.Item{
		{PublicID: "12345678", Model: "produto", Description: "Serra", Borrower: "Ana"},
		{PublicID: "22345678", Model: "produto", Description: "Chave"},
		{PublicID: "32345678", Model: "produto", Description: "Furadeira", Borrower: "Rui", Overdue: true},
	}}
	render := func() string {
		var b strings.Builder
		if err := pages.execute(&b, "customer/dashboard", a, a.Session); err != nil {
			t.Fatal(err)
		}
		return b.String()
	}
	if strings.Contains(render(), "Devoluções pendentes") {
		t.Fatal("pendências no plano gratuito")
	}
	a.Plan.Active = true
	html := render()
	late := strings.Index(html, "Furadeira · Com Rui · Em atraso")
	if late < 0 || strings.Index(html, "Serra · Com Ana") < late ||
		!strings.Contains(html, "Devoluções pendentes (2)") ||
		!strings.Contains(html, `href="/minhas/32345678/retiradas"`) {
		t.Fatal("pendências incorretas ou fora de ordem")
	}
	a.Items = a.Items[1:2]
	if strings.Contains(render(), "Devoluções pendentes") {
		t.Fatal("seção vazia de pendências")
	}
}

func TestLabelDownloadsByPlan(t *testing.T) {
	for _, plan := range []tags.Plan{{}, {Active: true}, {Active: true, Plus: true}, {Plus: true}} {
		var b strings.Builder
		data := views.NewDetail(tags.Details{Plan: plan, Item: tags.Item{PublicID: "12345678", Model: "produto"}}, "", tags.Activity{})
		if err := pages.execute(&b, "tags/detail", data, views.Session{}); err != nil {
			t.Fatal(err)
		}
		if strings.Contains(b.String(), "/etiquetas.pdf") != plan.Active || !strings.Contains(b.String(), "/qr.png?download=1") {
			t.Fatal(plan)
		}
	}
}
