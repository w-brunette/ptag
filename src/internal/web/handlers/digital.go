package handlers

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/labstack/echo/v4"
	access "github.com/w-brunette/ptag/src/internal/access/api"
	admin "github.com/w-brunette/ptag/src/internal/admin/api"
	"github.com/w-brunette/ptag/src/internal/web/views"
	tags "github.com/w-brunette/ptag/src/tags/api"
)

// The composition root supplies the rendering and payment adapters.
type Documents interface {
	QRCode(content string, size int) ([]byte, error)
	LabelSheet(png []byte, id string) ([]byte, error)
}

type Pix interface {
	Enabled() bool
	RecipientName() string
	Payload(txid string, cents int64) string
}

type Digital struct {
	Documents Documents
	Pix       Pix
	Admin     admin.Service
	Access    access.Service
	Tags      tags.Service
	Origin    string
	Local     bool
}

func (d Digital) Register(e *echo.Echo) {
	e.Use(func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			if c.Path() == "/" && c.Request().Method == http.MethodGet {
				if cookie, err := c.Cookie("ptag_session"); err == nil {
					c.Response().Header().Set("Cache-Control", "no-store")
					customer, err := d.Access.Current(c.Request().Context(), cookie.Value)
					if err == nil {
						if customer.Admin {
							return c.Redirect(303, workspace(customer))
						}
						c.Set("customer", customer)
					} else if !errors.Is(err, access.ErrInvalid) {
						return err
					}
				}
			}
			return next(c)
		}
	})
	g := e.Group("", func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			c.Response().Header().Set("Cache-Control", "no-store")
			return next(c)
		}
	})
	g.GET("/entrar", func(c echo.Context) error {
		if cookie, err := c.Cookie("ptag_session"); err == nil {
			customer, err := d.Access.Current(c.Request().Context(), cookie.Value)
			if err == nil {
				return c.Redirect(http.StatusSeeOther, workspace(customer))
			}
			if !errors.Is(err, access.ErrInvalid) {
				return err
			}
		}
		return c.Render(200, "auth/request", views.Auth{})
	})
	g.GET("/acesso", func(c echo.Context) error { return c.Redirect(http.StatusSeeOther, "/entrar") })
	requestLink := func(c echo.Context, model string) error {
		email := c.FormValue("email")
		err := d.Access.Request(c.Request().Context(), email, model)
		if err != nil {
			var message string
			switch {
			case errors.Is(err, access.ErrInvalid):
				message = "Confira o endereço de e-mail."
			case errors.Is(err, access.ErrTooManyLinks):
				return c.Render(http.StatusTooManyRequests, "auth/limit", views.Auth{})
			default:
				return c.String(503, "Não foi possível enviar o link. Tente novamente.")
			}
			return c.Render(200, "auth/request", views.Auth{Message: message, Email: email})
		}
		return c.Render(200, "auth/sent", views.Auth{Local: d.Local})
	}
	g.POST("/entrar", func(c echo.Context) error { return requestLink(c, "") })
	g.POST("/acesso", func(c echo.Context) error { return requestLink(c, c.FormValue("modelo")) })
	g.GET("/confirmar", d.openLink)
	g.POST("/confirmar", d.confirm)
	g.POST("/sair", func(c echo.Context) error {
		if cookie, err := c.Cookie("ptag_session"); err == nil {
			if err = d.Access.Logout(c.Request().Context(), cookie.Value); err != nil {
				return err
			}
		}
		c.SetCookie(d.sessionCookie("", -1))
		return c.Redirect(303, "/")
	})
	authenticated := func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			cookie, err := c.Cookie("ptag_session")
			if err != nil {
				return d.redirectToLogin(c)
			}
			customer, err := d.Access.Current(c.Request().Context(), cookie.Value)
			if errors.Is(err, access.ErrInvalid) {
				return d.redirectToLogin(c)
			}
			if err != nil {
				return err
			}
			c.Set("owner", customer.ID)
			customer.TrialAvailable = customer.TrialAvailable && d.Access.AdminEnabled()
			c.Set("customer", customer)
			err = next(c)
			if errors.Is(err, tags.ErrUnavailable) {
				return echo.ErrNotFound
			}
			return err
		}
	}
	private := g.Group("/minhas", authenticated, requireCustomer)
	if d.Access.AdminEnabled() {
		d.registerAdmin(g.Group("/admin", authenticated, d.requireAdmin))
		g.POST("/admin/voltar", d.returnToAdmin, authenticated)
		private.POST("/teste", func(c echo.Context) error {
			err := d.Admin.ActivateTrial(c.Request().Context(), owner(c))
			if err != nil && !errors.Is(err, admin.ErrConflict) {
				return err
			}
			return c.Redirect(303, "/minhas/assinatura")
		})
	}
	private.POST("/nome", func(c echo.Context) error {
		err := d.Access.SetInitialName(c.Request().Context(), owner(c), c.FormValue("nome"))
		if errors.Is(err, access.ErrName) {
			return c.Redirect(303, "/minhas?nome=invalido")
		}
		if err != nil {
			return err
		}
		return c.Redirect(303, "/minhas")
	})
	private.GET("/assinatura", d.subscription)
	private.POST("/assinatura", d.subscription)
	private.GET("/:id/retiradas", d.loans)
	private.POST("/:id/retiradas", d.loans)
	private.GET("", d.customerPage("dashboard"))
	private.GET("/mensagens", d.inbox)
	private.GET("/tags", d.customerPage("list"))
	private.POST("/nova", func(c echo.Context) error {
		id, err := d.Tags.IssueQR(c.Request().Context(), owner(c), c.FormValue("modelo"), c.FormValue("pedido"))
		if errors.Is(err, tags.ErrTagLimit) {
			return c.String(http.StatusConflict, err.Error())
		}
		if errors.Is(err, tags.ErrInvalid) {
			return echo.ErrBadRequest
		}
		if err != nil {
			return err
		}
		return c.Redirect(http.StatusSeeOther, "/minhas/"+id+"/editar")
	})
	private.GET("/:id", d.details)
	private.GET("/:id/foto", d.currentPhoto)
	private.GET("/:id/editar", d.details)
	private.POST("/:id/editar", d.publish)
	private.GET("/:id/qr.png", d.qr)
	private.GET("/:id/etiquetas.pdf", d.qr)
	private.POST("/:id/preferencias", func(c echo.Context) error {
		o := tags.Options{Lost: c.FormValue("perdido") == "sim", NotifyReads: c.FormValue("alertas") == "sim", AllowMessages: c.FormValue("mensagens") == "sim"}
		if err := d.Tags.Configure(c.Request().Context(), owner(c), c.Param("id"), o); err != nil {
			return err
		}
		return c.Redirect(303, "/minhas/"+c.Param("id")+"#preferencias")
	})
	private.POST("/:id/pausa", func(c echo.Context) error {
		if err := d.Tags.Pause(c.Request().Context(), owner(c), c.Param("id"), c.FormValue("pausa") == "sim"); err != nil {
			return err
		}
		return c.Redirect(303, "/minhas/"+c.Param("id"))
	})
	private.GET("/:id/revisoes/:number", func(c echo.Context) error {
		n, _ := strconv.Atoi(c.Param("number"))
		rev, err := d.Tags.Snapshot(c.Request().Context(), owner(c), c.Param("id"), n)
		if err != nil {
			return err
		}
		var tag tags.Details
		tag.PublicID = c.Param("id")
		tag.Revision = n
		tag.Current = rev
		return c.Render(200, "tags/snapshot", views.Snapshot{Tag: tag})
	})
}
func owner(c echo.Context) string { return c.Get("owner").(string) }
func (d Digital) sessionCookie(value string, maxAge int) *http.Cookie {
	return &http.Cookie{Name: "ptag_session", Value: value, MaxAge: maxAge, Path: "/", HttpOnly: true, Secure: strings.HasPrefix(d.Origin, "https://"), SameSite: http.SameSiteLaxMode}
}

const invalidName = "Informe seu nome com pelo menos uma letra e até 80 caracteres."

func (d Digital) openLink(c echo.Context) error {
	code := c.QueryParam("codigo")
	info, err := d.Access.LinkInfo(c.Request().Context(), code)
	if errors.Is(err, access.ErrInvalid) {
		return c.Render(200, "auth/request", views.Auth{Message: "Link usado ou expirado. Solicite outro acesso."})
	}
	if err != nil {
		return err
	}
	screen := "signup"
	if info.Existing {
		screen = "login"
		if info.IssueTag {
			screen = "issue"
		}
	}
	return c.Render(200, "auth/"+screen, views.Auth{Code: code})
}

func (d Digital) confirm(c echo.Context) error {
	r := c.Request()
	r.Body = http.MaxBytesReader(c.Response(), r.Body, 4096)
	if r.ParseForm() != nil {
		return echo.ErrBadRequest
	}
	code := r.PostForm.Get("codigo")
	session, id, err := d.Access.Confirm(r.Context(), code, r.PostForm.Get("nome"))
	if errors.Is(err, access.ErrName) {
		return c.Render(200, "auth/signup", views.Auth{Code: code, Message: invalidName})
	}
	if errors.Is(err, access.ErrInvalid) {
		return c.Render(200, "auth/request", views.Auth{Message: "Link usado ou expirado. Solicite outro acesso ou reinicie a emissão."})
	}
	if err != nil {
		return err
	}
	c.SetCookie(d.sessionCookie(session, 86400))
	destination := d.loginDestination(c)
	if d.Access.AdminEnabled() {
		customer, err := d.Access.Current(r.Context(), session)
		if err != nil {
			return err
		}
		if customer.Admin {
			return c.Redirect(303, "/admin")
		}
	}
	if id != "" {
		return c.Redirect(303, "/minhas/"+id+"/editar")
	}
	if destination != "" {
		return c.Redirect(303, destination)
	}
	return c.Redirect(303, "/minhas")
}

func (d Digital) redirectToLogin(c echo.Context) error {
	if c.Request().Method == http.MethodGet {
		target := ""
		switch c.Path() {
		case "/minhas/assinatura":
			target = "assinatura"
		case "/minhas/:id/retiradas":
			if tags.ValidID(c.Param("id")) {
				target = c.Param("id")
			}
		}
		if target != "" {
			cookie := d.sessionCookie(target, 900)
			cookie.Name = "ptag_destination"
			c.SetCookie(cookie)
		}
	}
	return c.Redirect(http.StatusSeeOther, "/entrar")
}

func (d Digital) loginDestination(c echo.Context) string {
	cookie, err := c.Cookie("ptag_destination")
	if err != nil {
		return ""
	}
	cleared := d.sessionCookie("", -1)
	cleared.Name = "ptag_destination"
	c.SetCookie(cleared)
	if cookie.Value == "assinatura" {
		return "/minhas/assinatura"
	}
	if !tags.ValidID(cookie.Value) {
		return ""
	}
	return "/minhas/" + strings.ToLower(cookie.Value) + "/retiradas"
}
