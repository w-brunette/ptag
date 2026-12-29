package handlers

import (
	"encoding/base64"
	"errors"
	"html/template"
	"net/http"

	"github.com/labstack/echo/v4"
	admin "github.com/w-brunette/ptag/src/internal/admin/api"
	"github.com/w-brunette/ptag/src/internal/web/views"
)

func (d Digital) subscription(c echo.Context) error {
	r := c.Request()
	ctx := r.Context()
	service := d.Admin
	id := owner(c)
	pay := views.Checkout{Enabled: d.Pix != nil && d.Pix.Enabled() && d.Access.AdminEnabled()}
	if r.Method == http.MethodPost {
		r.Body = http.MaxBytesReader(c.Response(), r.Body, 4096)
		if r.ParseForm() != nil {
			return echo.ErrBadRequest
		}
		f := r.PostForm
		var err error
		if f.Get("acao") == "assinar" {
			if !pay.Enabled {
				return c.String(503, "Pagamento via Pix indisponível.")
			}
			if f.Get("periodo") == "anual" {
				plan, err := d.Tags.Plan(ctx, id)
				if err != nil {
					return err
				}
				if plan.Active && plan.Plus {
					return c.String(409, "Aguarde o fim do Proteção Plus para contratar o Proteção.")
				}
			}
			err = service.Subscribe(ctx, id, f.Get("periodo"))
		} else {
			err = service.UpdateOrder(ctx, id, f.Get("pedido"), f.Get("acao"))
		}
		switch {
		case errors.Is(err, admin.ErrInvalid):
			return echo.ErrBadRequest
		case errors.Is(err, admin.ErrMissing):
			return echo.ErrNotFound
		case err != nil:
			return err
		}
		return c.Redirect(303, "/minhas/assinatura")
	}
	order, err := service.Order(ctx, id)
	if err != nil {
		return err
	}
	pay.Order = order
	if pay.Enabled && order.Txid != "" && order.ReportedAt == nil {
		pay.Recipient = d.Pix.RecipientName()
		pay.Code = d.Pix.Payload(order.Txid, order.AmountCents)
		png, err := d.Documents.QRCode(pay.Code, 512)
		if err != nil {
			return err
		}
		pay.QR = template.URL("data:image/png;base64," + base64.StdEncoding.EncodeToString(png))
	}
	plan, err := d.Tags.Plan(ctx, id)
	if err != nil {
		return err
	}
	pay.Plus = (plan.Active && plan.Plus) || c.QueryParam("plano") == "plus"
	return c.Render(200, "customer/subscription", views.Subscription{Session: views.SessionFor(c.Get("customer")), Plan: plan, Checkout: pay})
}
