package web

import (
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/labstack/echo/v4"
	access "github.com/w-brunette/ptag/src/internal/access/api"
	admin "github.com/w-brunette/ptag/src/internal/admin/api"
	tags "github.com/w-brunette/ptag/src/tags/api"
)

type adminPage struct {
	Start, End                                            string
	Receipts                                              []admin.CustomerReceipt
	Trials                                                []admin.TrialRequest
	Screen, Search, Filter, Month, Today, Notice, Problem string
	Previous, Next                                        string
	Page                                                  int
	Metrics                                               admin.Metrics
	Customers                                             []admin.Customer
	Payments                                              []admin.Payment
	Orders                                                []admin.Order
	Detail                                                admin.Details
}

func (d Digital) requireAdmin(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		customer := c.Get("customer").(access.Customer)
		if !customer.Admin || customer.Impersonating() {
			return echo.ErrForbidden
		}
		if strings.EqualFold(c.Param("id"), customer.ActorID) {
			return echo.ErrForbidden
		}
		c.Response().Header().Set("Referrer-Policy", "same-origin")
		if c.Request().Method == http.MethodPost {
			req := c.Request()
			req.Body = http.MaxBytesReader(c.Response(), req.Body, 8<<10)
			if err := req.ParseForm(); err != nil {
				return echo.ErrBadRequest
			}
		}
		return next(c)
	}
}

func (d Digital) registerAdmin(g *echo.Group) {
	service := d.Admin
	g.POST("/clientes/:id/acessar", d.accessAsCustomer)
	customers := adminList(service, "clientes")
	g.GET("/clientes", customers)
	g.GET("", func(c echo.Context) error {
		// Preserve existing search and filter links.
		if len(c.QueryParams()) != 0 {
			return customers(c)
		}
		m, err := service.Overview(c.Request().Context(), time.Now().In(saoPaulo).Format("2006-01")+"-01")
		if err != nil {
			return err
		}
		orders, err := service.Pending(c.Request().Context(), "conferir", 5, 0)
		if err != nil {
			return err
		}
		return render(c, 200, "page.html", view{Admin: &adminPage{Screen: "overview", Metrics: m, Orders: orders}})
	})
	g.GET("/testes", adminList(service, "testes"))
	g.POST("/clientes/:id/teste", func(c echo.Context) error {
		id := c.Param("id")
		if !tags.ValidID(id) {
			return echo.ErrNotFound
		}
		err := service.ApproveTrial(c.Request().Context(), owner(c), id)
		if errors.Is(err, admin.ErrConflict) {
			return renderAdminError(c, 409, "Não há pedido de teste pendente para esta conta. Confira a vigência do plano.")
		}
		if err != nil {
			return err
		}
		return c.Redirect(303, "/admin/testes?feito=aprovado")
	})
	g.GET("/assinaturas", adminList(service, "assinaturas"))
	g.POST("/clientes/:id/pix", adminCustomer(service))
	g.GET("/pagamentos", adminList(service, "pagamentos"))
	g.GET("/recebimentos", adminList(service, "recebimentos"))
	g.POST("/convites", func(c echo.Context) error {
		err := d.Access.Request(c.Request().Context(), c.Request().PostForm.Get("email"), "")
		switch {
		case errors.Is(err, access.ErrInvalid):
			return renderAdminError(c, 400, "Confira o e-mail do cliente.")
		case errors.Is(err, access.ErrTooManyLinks):
			return renderAdminError(c, 429, "Aguarde 15 minutos antes de reenviar o convite.")
		case err != nil:
			return renderAdminError(c, 503, "Não foi possível enviar o convite.")
		}
		return c.Redirect(303, "/admin/clientes?feito=convite")
	})
	g.GET("/clientes/:id", adminCustomer(service))
	g.POST("/clientes/:id/plano", adminCustomer(service))
	g.POST("/clientes/:id/pagamentos", adminCustomer(service))
	g.POST("/clientes/:id/anular", adminCustomer(service))
}

func renderAdminError(c echo.Context, status int, msg string) error {
	return render(c, status, "page.html", view{Admin: &adminPage{Screen: "erro", Problem: msg}})
}

func adminList(service admin.Service, screen string) echo.HandlerFunc {
	return func(c echo.Context) error {
		ctx := c.Request().Context()
		p := adminPage{Screen: screen, Page: 1, Month: time.Now().In(saoPaulo).Format("2006-01")}
		if raw := c.QueryParam("pagina"); raw != "" {
			n, err := strconv.Atoi(raw)
			if err != nil || n < 1 || n > 100000 {
				return echo.ErrBadRequest
			}
			p.Page = n
		}
		params := url.Values{}
		if screen == "testes" {
			if c.QueryParam("feito") == "aprovado" {
				p.Notice = "Teste de 7 dias liberado. A confirmação será enviada por e-mail."
			}
		} else if screen == "assinaturas" {
			p.Filter = c.QueryParam("status")
			if p.Filter != "" {
				params.Set("status", p.Filter)
			}
			p.Today = time.Now().In(saoPaulo).Format("2006-01-02")
		} else if screen == "recebimentos" {
			p.Start, p.End = c.QueryParam("inicio"), c.QueryParam("fim")
			p.Search = strings.TrimSpace(c.QueryParam("q"))
			if !c.QueryParams().Has("inicio") && !c.QueryParams().Has("fim") {
				first, _ := time.Parse("2006-01", p.Month)
				p.Start = first.Format(time.DateOnly)
				p.End = first.AddDate(0, 1, -1).Format(time.DateOnly)
			}
			params.Set("inicio", p.Start)
			params.Set("fim", p.End)
			params.Set("q", p.Search)
		} else if screen == "pagamentos" {
			if raw := c.QueryParam("mes"); raw != "" {
				if _, err := time.Parse("2006-01", raw); err != nil || raw < "2000-01" {
					return echo.ErrBadRequest
				}
				p.Month = raw
			}
			params.Set("mes", p.Month)
		} else {
			p.Search = strings.TrimSpace(c.QueryParam("q"))
			p.Filter = c.QueryParam("plano")
			params.Set("q", p.Search)
			params.Set("plano", p.Filter)
			if c.QueryParam("feito") == "convite" {
				p.Notice = "Link de acesso enviado. A conta será criada quando o cliente confirmar o e-mail."
			}
		}
		var err error
		month := p.Month + "-01"
		offset := (p.Page - 1) * admin.PageSize
		more := false
		if screen == "testes" {
			p.Trials, err = service.PendingTrials(ctx, offset)
			if len(p.Trials) > admin.PageSize {
				more = true
				p.Trials = p.Trials[:admin.PageSize]
			}
		} else if screen == "assinaturas" {
			p.Orders, err = service.Pending(ctx, p.Filter, admin.PageSize+1, offset)
			if len(p.Orders) > admin.PageSize {
				more = true
				p.Orders = p.Orders[:admin.PageSize]
			}
		} else if screen == "recebimentos" {
			p.Receipts, err = service.Receipts(ctx, p.Start, p.End, p.Search, offset)
			if len(p.Receipts) > admin.PageSize {
				more = true
				p.Receipts = p.Receipts[:admin.PageSize]
			}
			if len(p.Receipts) > 0 {
				p.Metrics.Revenue = p.Receipts[0].Total
			} else if p.Page > 1 && err == nil {
				return echo.ErrNotFound
			}
		} else if screen == "clientes" {
			p.Customers, err = service.Customers(ctx, p.Search, p.Filter, offset)
			if len(p.Customers) > admin.PageSize {
				more = true
				p.Customers = p.Customers[:admin.PageSize]
			}
		} else {
			p.Metrics, err = service.Overview(ctx, month)
			if err != nil {
				return err
			}
			p.Payments, err = service.Payments(ctx, month, offset)
			if len(p.Payments) > admin.PageSize {
				more = true
				p.Payments = p.Payments[:admin.PageSize]
			}
		}
		if errors.Is(err, admin.ErrInvalid) {
			return echo.ErrBadRequest
		}
		if err != nil {
			return err
		}
		if p.Page > 1 {
			params.Set("pagina", strconv.Itoa(p.Page-1))
			p.Previous = "?" + params.Encode()
		}
		if more {
			params.Set("pagina", strconv.Itoa(p.Page+1))
			p.Next = "?" + params.Encode()
		}
		return render(c, 200, "page.html", view{Admin: &p})
	}
}

func adminCustomer(service admin.Service) echo.HandlerFunc {
	return func(c echo.Context) error {
		ctx := c.Request().Context()
		id := c.Param("id")
		if !tags.ValidID(id) {
			return echo.ErrNotFound
		}
		p := adminPage{Screen: "cliente", Today: time.Now().In(saoPaulo).Format("2006-01-02")}
		status := 200
		var err error
		if c.Request().Method == http.MethodPost {
			f := c.Request().PostForm
			var done string
			switch c.Path() {
			case "/admin/clientes/:id/pix":
				done = "pix"
				err = service.ConfirmPix(ctx, owner(c), id, admin.PixConfirmation{
					Txid: f.Get("pedido"), Reference: f.Get("referencia"), PaidOn: f.Get("data"),
				})
				if errors.Is(err, admin.ErrConflict) {
					return renderAdminError(c, 409, "Pedido já processado, cancelado ou referência em uso. Confira os pedidos Pix e os recebimentos.")
				}
				if errors.Is(err, admin.ErrInvalid) {
					return renderAdminError(c, 422, "Confira a data e a referência do Pix recebido.")
				}
			case "/admin/clientes/:id/plano":
				done = "plano"
				date := f.Get("ate")
				if f.Get("cancelar") == "sim" {
					date = "gratuito"
				} else if date == "gratuito" {
					date = ""
				}
				err = service.SetPlan(ctx, owner(c), id, f.Get("anterior"), date, f.Get("avisar") == "sim")
			case "/admin/clientes/:id/pagamentos":
				done = "recebido"
				err = service.Record(ctx, owner(c), id, admin.PaymentInput{
					Amount: f.Get("valor"), Method: f.Get("meio"), Reference: f.Get("referencia"), PaidOn: f.Get("data"),
				})
			case "/admin/clientes/:id/anular":
				done = "anulado"
				n, parseErr := strconv.ParseInt(f.Get("pagamento"), 10, 64)
				if parseErr != nil || n <= 0 {
					return echo.ErrBadRequest
				}
				err = service.Void(ctx, owner(c), id, n)
			default:
				return echo.ErrNotFound
			}
			switch {
			case err == nil:
				return c.Redirect(303, "/admin/clientes/"+id+"?feito="+done)
			case errors.Is(err, admin.ErrMissing):
				return echo.ErrNotFound
			case errors.Is(err, admin.ErrInvalid):
				status = 422
				p.Problem = "Confira o valor, a data e a referência do recebimento."
				if done == "plano" {
					p.Problem = "Escolha uma data futura para o fim do plano."
				}
			case errors.Is(err, admin.ErrConflict):
				status = 409
				p.Problem = "Essa referência já está em uso. Confira o lançamento antes de registrar novamente."
				if done == "plano" {
					p.Problem = "A vigência mudou ou já tem essa data. Confira o plano atual."
				}
			default:
				return err
			}
		} else {
			p.Notice = map[string]string{"pix": "Pix registrado e plano atualizado. Confirmação por e-mail agendada.", "plano": "Plano atualizado.", "recebido": "Recebimento registrado. A vigência do plano não mudou.", "anulado": "Registro anulado. Nenhum estorno bancário foi realizado."}[c.QueryParam("feito")]
		}
		p.Detail, err = service.Details(ctx, id)
		if errors.Is(err, admin.ErrMissing) {
			return echo.ErrNotFound
		}
		if err != nil {
			return err
		}
		return render(c, status, "page.html", view{Admin: &p})
	}
}
