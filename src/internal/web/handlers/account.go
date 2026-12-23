package handlers

import (
	"crypto/rand"
	"net/http"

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
			return c.Render(200, "tags/list", views.TagList{Session: session, Items: items, Plan: plan, RequestID: rand.Text(), TagStatus: c.QueryParam("situacao")})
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
			a.Activity.Activity, err = d.Tags.Activity(c.Request().Context(), owner(c), "")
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
