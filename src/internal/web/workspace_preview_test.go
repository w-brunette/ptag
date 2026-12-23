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
			[]string{"Visão geral", "Clientes", "Pedidos Pix", "Pagamentos", "Área do cliente", `<span class="counter">2</span>`}, "Criar minha primeira tag"},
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
