package web

import (
	"encoding/base64"
	"errors"
	"html/template"
	"net/http"

	"github.com/labstack/echo/v4"
	qrcode "github.com/skip2/go-qrcode"
	"github.com/w-brunette/ptag/src/internal/admin"
)

type checkout struct {
	Enabled         bool
	Order           admin.Order
	Code, Recipient string
	QR              template.URL
}

func (d Digital) subscription(c echo.Context) error {
	r := c.Request()
	ctx := r.Context()
	store := admin.Store{DB: d.Access.DB}
	id := owner(c)
	pay := checkout{Enabled: d.Pix.Key != "" && d.AdminEmail != ""}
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
			err = store.Subscribe(ctx, id, f.Get("periodo"))
		} else {
			err = store.UpdateOrder(ctx, id, f.Get("pedido"), f.Get("acao"))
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
	order, err := store.Order(ctx, id)
	if err != nil {
		return err
	}
	pay.Order = order
	if pay.Enabled && order.Txid != "" && order.ReportedAt == nil {
		pay.Recipient = d.Pix.Name
		pay.Code = d.Pix.Payload(order.Txid, order.AmountCents)
		png, err := qrcode.Encode(pay.Code, qrcode.Medium, 512)
		if err != nil {
			return err
		}
		pay.QR = template.URL("data:image/png;base64," + base64.StdEncoding.EncodeToString(png))
	}
	plan, err := d.Tags.Manager.Plan(ctx, id)
	if err != nil {
		return err
	}
	return account(c, accountView{Screen: "subscription", Plan: plan, Checkout: pay})
}
