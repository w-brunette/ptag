package web

import (
	"strings"
	"testing"

	"github.com/w-brunette/ptag/src/internal/admin"
	"github.com/w-brunette/ptag/src/tags"
)

func TestWorkspaceNavigation(t *testing.T) {
	for _, tc := range []struct {
		name   string
		data   view
		want   []string
		absent string
	}{
		{"gratuito", view{Account: accountView{Screen: "subscription"}},
			[]string{"Meu plano", "Plano gratuito", "R$ 0", "Ativo", "Sem vencimento", "Plano Proteção", "Mensal · R$ 9,90", "Anual · R$ 99,90"}, "Renovar assinatura"},
		{"tags", view{SignedIn: true, Account: accountView{Screen: "list", Items: []tags.Item{{PublicID: "12345678", Model: "produto", Description: "Furadeira", Revision: 2}}}},
			[]string{"Minhas tags", "Retiradas", "Meu plano", `href="/minhas/12345678">QR Code`, `id="tag-filter"`}, "Painel administrativo"},
		{"protecao", view{SignedIn: true, ProtectionActive: true, Account: accountView{Screen: "list"}}, []string{"Minhas tags"}, `class="plan-link"`},
		{"admin", view{SignedIn: true, Admin: &adminPage{Screen: "overview", Metrics: admin.Metrics{ReportedPix: 2, OpenPix: 7}}},
			[]string{"Visão geral", "Clientes", "Pedidos Pix", "Pagamentos", `<span class="counter">2</span>`}, "Área do cliente"},
		{"login", view{Account: accountView{Screen: "request"}}, []string{"Entrar ou criar conta"}, "workspace-nav"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var b strings.Builder
			if err := page.ExecuteTemplate(&b, "page.html", tc.data); err != nil {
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
	a := accountView{Screen: "dashboard", DisplayName: "Ana", Plan: tags.Plan{Active: true}, Items: []tags.Item{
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
	if err := page.ExecuteTemplate(&b, "page.html", view{SignedIn: true, ProtectionActive: true, Account: a}); err != nil {
		t.Fatal(err)
	}
	dashboard := b.String()
	b.Reset()
	a.Screen = "list"
	a.TagStatus = "late"
	if err := page.ExecuteTemplate(&b, "page.html", view{SignedIn: true, ProtectionActive: true, Account: a}); err != nil {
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
