package handlers

import (
	"errors"
	"net/http"

	"github.com/labstack/echo/v4"
	access "github.com/w-brunette/ptag/src/internal/access/api"
	tags "github.com/w-brunette/ptag/src/tags/api"
)

func workspace(customer access.Customer) string {
	if customer.Admin && !customer.Impersonating() {
		return "/admin"
	}
	return "/minhas"
}

func requireCustomer(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		customer := c.Get("customer").(access.Customer)
		if customer.Admin && !customer.Impersonating() {
			if c.Request().Method == http.MethodGet {
				return c.Redirect(303, "/admin")
			}
			return echo.ErrForbidden
		}
		// A form in another tab may belong to a previous customer. Tag-specific
		// writes already verify ownership using the tag ID in the path.
		if c.Request().Method == http.MethodPost && c.Param("id") == "" {
			expected := ""
			if customer.Impersonating() {
				expected = customer.ID
			}
			if c.QueryParam("como") != expected {
				return echo.ErrConflict
			}
		}
		return next(c)
	}
}

func (d Digital) accessAsCustomer(c echo.Context) error {
	target := c.Param("id")
	if !tags.ValidID(target) {
		return echo.ErrNotFound
	}
	cookie, err := c.Cookie("ptag_session")
	if err != nil {
		return echo.ErrForbidden
	}
	err = d.Access.StartImpersonation(c.Request().Context(), cookie.Value, target)
	if errors.Is(err, access.ErrInvalid) {
		return echo.ErrNotFound
	}
	if err != nil {
		return err
	}
	return c.Redirect(303, "/minhas")
}

func (d Digital) returnToAdmin(c echo.Context) error {
	customer := c.Get("customer").(access.Customer)
	if !customer.Impersonating() {
		return echo.ErrForbidden
	}
	cookie, err := c.Cookie("ptag_session")
	if err != nil {
		return echo.ErrForbidden
	}
	err = d.Access.EndImpersonation(c.Request().Context(), cookie.Value, customer.ID)
	if errors.Is(err, access.ErrInvalid) {
		return echo.ErrForbidden
	}
	if err != nil {
		return err
	}
	return c.Redirect(303, "/admin/clientes/"+customer.ID)
}
