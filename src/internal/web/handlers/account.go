package handlers

import (
	"crypto/rand"
	"net/http"
	"strconv"

	"github.com/labstack/echo/v4"
	"github.com/w-brunette/ptag/src/internal/web/views"
)

func (d Digital) customerPage(screen string) echo.HandlerFunc {
	return func(c echo.Context) error {
		items, err := d.Tags.List(c.Request().Context(), owner(c))
		if err != nil {
			return err
		}
		plan, err := d.Tags.Plan(c.Request().Context(), owner(c))
		if err != nil {
			return err
		}
		session := views.SessionFor(c.Get("customer"))
		if screen == "list" {
			return c.Render(200, "tags/list", views.TagList{Session: session, Items: items, Plan: plan, RequestID: rand.Text(), TagModel: c.QueryParam("tipo"), TagStatus: c.QueryParam("situacao")})
		}
		if c.QueryParam("aba") == "retiradas" {
			if !plan.Active {
				return c.Redirect(http.StatusSeeOther, "/minhas/assinatura")
			}
			inventory := views.SummarizeLoans(items)
			return c.Render(200, "tags/inventory", views.TagList{Session: session, Items: inventory.Loans, Plan: plan, Inventory: inventory, IsInventory: true})
		}
		a := views.Dashboard{Subscription: views.Subscription{Session: session, Plan: plan}, Items: items}
		a.Checkout.Order, err = d.Admin.Order(c.Request().Context(), owner(c))
		if err != nil {
			return err
		}
		if plan.Active && len(items) > 0 {
			a.Activity.Stats, err = d.Tags.Activity(c.Request().Context(), owner(c), "")
			if err != nil {
				return err
			}
			a.Activity.ShowLoans = true
		}
		if c.QueryParam("nome") == "invalido" {
			a.Message = invalidName
		}
		return c.Render(200, "customer/dashboard", a)
	}
}

func (d Digital) inbox(c echo.Context) error {
	ctx := c.Request().Context()
	plan, err := d.Tags.Plan(ctx, owner(c))
	if err != nil {
		return err
	}
	if !plan.Active {
		return c.Redirect(http.StatusSeeOther, "/minhas/assinatura")
	}
	const size = 25
	page := 1
	if raw := c.QueryParam("pagina"); raw != "" {
		n, err := strconv.ParseUint(raw, 10, 32)
		if err != nil || n == 0 {
			return echo.ErrBadRequest
		}
		page = int(n)
	}
	messages, err := d.Tags.Inbox(ctx, owner(c), (page-1)*size, size+1)
	if err != nil {
		return err
	}
	data := views.Inbox{Messages: messages, Page: page, Previous: page - 1}
	if len(messages) > size {
		data.Next = page + 1
		data.Messages = messages[:size]
	}
	return c.Render(200, "customer/inbox", data)
}
