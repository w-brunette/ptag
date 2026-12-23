package web

import (
	"bytes"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"html/template"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/labstack/echo/v4"
	qrcode "github.com/skip2/go-qrcode"
	"github.com/w-brunette/ptag/src/internal/access"
	"github.com/w-brunette/ptag/src/internal/admin"
	"github.com/w-brunette/ptag/src/internal/pix"
	"github.com/w-brunette/ptag/src/tags"
)

type Digital struct {
	Pix        pix.Recipient
	AdminEmail string
	Access     access.Service
	Tags       tags.Service
	Origin     string
	Local      bool
}
type accountView struct {
	TagStatus                                    string
	TrialAvailable, TrialPending                 bool
	TrialUntil                                   *time.Time
	Activity                                     tags.Activity
	DisplayName                                  string
	Inventory                                    inventory
	Checkout                                     checkout
	ActingID, ActingEmail                        string
	Ledger                                       tags.Ledger
	Movement                                     tags.Movement
	Today                                        string
	Plan                                         tags.Plan
	Screen, Code, URL, Message, RequestID, Email string
	Local                                        bool
	Items                                        []tags.Item
	Tag                                          tags.Details
}

func photoURL(data []byte) template.URL {
	if len(data) == 0 {
		return ""
	}
	kind := http.DetectContentType(data)
	if kind != "image/jpeg" && kind != "image/png" {
		return ""
	}
	return template.URL("data:" + kind + ";base64," + base64.StdEncoding.EncodeToString(data))
}

func (d Digital) Register(e *echo.Echo) {
	d.Access.AdminEmail = d.AdminEmail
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
		return account(c, accountView{Screen: "request"})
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
				return render(c, http.StatusTooManyRequests, "page.html", view{Account: accountView{Screen: "limit"}})
			default:
				return c.String(503, "Não foi possível enviar o link. Tente novamente.")
			}
			return account(c, accountView{Screen: "request", Message: message, Email: email})
		}
		return account(c, accountView{Screen: "sent", Local: d.Local})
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
			customer.TrialAvailable = customer.TrialAvailable && d.AdminEmail != ""
			c.Set("customer", customer)
			err = next(c)
			if errors.Is(err, tags.ErrUnavailable) {
				return echo.ErrNotFound
			}
			return err
		}
	}
	private := g.Group("/minhas", authenticated, requireCustomer)
	if d.AdminEmail != "" {
		d.registerAdmin(g.Group("/admin", authenticated, d.requireAdmin))
		g.POST("/admin/voltar", d.returnToAdmin, authenticated)
		private.POST("/teste", func(c echo.Context) error {
			err := (admin.Store{DB: d.Access.DB}).RequestTrial(c.Request().Context(), owner(c))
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
	private.GET("/tags", d.customerPage("list"))
	private.POST("/nova", func(c echo.Context) error {
		id, err := d.Tags.Manager.IssueQR(c.Request().Context(), owner(c), c.FormValue("modelo"), c.FormValue("pedido"))
		if errors.Is(err, tags.ErrInvalid) {
			return echo.ErrBadRequest
		}
		if err != nil {
			return err
		}
		return c.Redirect(http.StatusSeeOther, "/minhas/"+id+"/editar")
	})
	private.GET("/:id", d.details)
	private.GET("/:id/editar", d.details)
	private.POST("/:id/editar", d.publish)
	private.GET("/:id/qr.png", d.qr)
	private.GET("/:id/etiquetas.pdf", d.qr)
	private.POST("/:id/preferencias", func(c echo.Context) error {
		o := tags.Options{Lost: c.FormValue("perdido") == "sim", NotifyReads: c.FormValue("alertas") == "sim", AllowMessages: c.FormValue("mensagens") == "sim"}
		if err := d.Tags.Manager.Configure(c.Request().Context(), owner(c), c.Param("id"), o); err != nil {
			return err
		}
		return c.Redirect(303, "/minhas/"+c.Param("id")+"#preferencias")
	})
	private.POST("/:id/pausa", func(c echo.Context) error {
		if err := d.Tags.Manager.Pause(c.Request().Context(), owner(c), c.Param("id"), c.FormValue("pausa") == "sim"); err != nil {
			return err
		}
		return c.Redirect(303, "/minhas/"+c.Param("id"))
	})
	private.GET("/:id/revisoes/:number", func(c echo.Context) error {
		n, _ := strconv.Atoi(c.Param("number"))
		rev, err := d.Tags.Manager.Snapshot(c.Request().Context(), owner(c), c.Param("id"), n)
		if err != nil {
			return err
		}
		var tag tags.Details
		tag.PublicID = c.Param("id")
		tag.Revision = n
		tag.Current = rev
		tag.Current.Fields = rev.PublicFields()
		return account(c, accountView{Screen: "snapshot", Tag: tag})
	})
}
func (d Digital) customerPage(screen string) echo.HandlerFunc {
	return func(c echo.Context) error {
		items, err := d.Tags.Manager.List(c.Request().Context(), owner(c))
		if err != nil {
			return err
		}
		plan, err := d.Tags.Manager.Plan(c.Request().Context(), owner(c))
		if err != nil {
			return err
		}
		a := accountView{Screen: screen, Items: items, Plan: plan}
		switch {
		case screen == "list":
			a.RequestID = rand.Text()
			a.TagStatus = c.QueryParam("situacao")
		case c.QueryParam("aba") == "retiradas":
			if !plan.Active {
				return c.Redirect(http.StatusSeeOther, "/minhas/assinatura")
			}
			a.Screen = "inventory"
			a.Inventory = summarizeLoans(items)
			a.Items = a.Inventory.Loans
		default:
			a.Checkout.Order, err = (admin.Store{DB: d.Access.DB}).Order(c.Request().Context(), owner(c))
			if err != nil {
				return err
			}
			if plan.Active && len(items) > 0 {
				a.Activity, err = d.Tags.Manager.Activity(c.Request().Context(), owner(c), "")
				if err != nil {
					return err
				}
			}
			if c.QueryParam("nome") == "invalido" {
				a.Message = invalidName
			}
		}
		return account(c, a)
	}
}

func owner(c echo.Context) string { return c.Get("owner").(string) }
func account(c echo.Context, a accountView) error {
	return render(c, 200, "page.html", view{Account: a})
}
func (d Digital) sessionCookie(value string, maxAge int) *http.Cookie {
	return &http.Cookie{Name: "ptag_session", Value: value, MaxAge: maxAge, Path: "/", HttpOnly: true, Secure: strings.HasPrefix(d.Origin, "https://"), SameSite: http.SameSiteLaxMode}
}

const invalidName = "Informe seu nome com pelo menos uma letra e até 80 caracteres."

func (d Digital) openLink(c echo.Context) error {
	code := c.QueryParam("codigo")
	info, err := d.Access.LinkInfo(c.Request().Context(), code)
	if errors.Is(err, access.ErrInvalid) {
		return account(c, accountView{Screen: "request", Message: "Link usado ou expirado. Solicite outro acesso."})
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
	return account(c, accountView{Screen: screen, Code: code})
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
		return account(c, accountView{Screen: "signup", Code: code, Message: invalidName})
	}
	if errors.Is(err, access.ErrInvalid) {
		return account(c, accountView{Screen: "request", Message: "Link usado ou expirado. Solicite outro acesso ou reinicie a emissão."})
	}
	if err != nil {
		return err
	}
	c.SetCookie(d.sessionCookie(session, 86400))
	destination := d.loginDestination(c)
	if d.AdminEmail != "" {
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

func (d Digital) details(c echo.Context) error {
	tag, err := d.Tags.Manager.Details(c.Request().Context(), owner(c), c.Param("id"))
	if err != nil {
		return err
	}
	a := accountView{Screen: "detail", Tag: tag, URL: d.Origin + "/t/" + tag.PublicID}
	editor := strings.HasSuffix(c.Path(), "/editar")
	if tag.Plan.Active && !editor {
		a.Activity, err = d.Tags.Manager.Activity(c.Request().Context(), owner(c), tag.PublicID)
		if err != nil {
			return err
		}
	}
	return render(c, 200, "page.html", view{Account: a, Editor: editor, Model: tag.Model})
}
func (d Digital) qr(c echo.Context) error {
	id := c.Param("id")
	if _, err := d.Tags.Manager.Details(c.Request().Context(), owner(c), id); err != nil {
		return err
	}
	png, err := qrcode.Encode(d.Origin+"/t/"+id, qrcode.Medium, 768)
	if err != nil {
		return err
	}
	if strings.HasSuffix(c.Path(), "/etiquetas.pdf") {
		data, err := labelSheet(png, id)
		if err != nil {
			return err
		}
		c.Response().Header().Set("Content-Disposition", "attachment; filename=ptag-"+id+".pdf")
		return c.Blob(200, "application/pdf", data)
	}
	if c.QueryParam("download") == "1" {
		c.Response().Header().Set("Content-Disposition", "attachment; filename=ptag-"+id+".png")
	}
	return c.Blob(200, "image/png", png)
}

func (d Digital) publish(c echo.Context) error {
	req := c.Request()
	if err := req.ParseMultipartForm(6 << 20); err != nil {
		return c.String(400, "Confira o tamanho da foto.")
	}
	var edit tags.Edit
	var err error
	edit.Base, err = strconv.Atoi(c.FormValue("revision"))
	if err != nil || json.Unmarshal([]byte(c.FormValue("fields")), &edit.Profile.Fields) != nil {
		return c.String(400, "Campos inválidos.")
	}
	edit.Profile.Description = strings.TrimSpace(c.FormValue("description"))
	edit.KeepPhoto = c.FormValue("keep") == "true"
	f, _, err := req.FormFile("photo")
	if err == nil {
		defer f.Close()
		data, err := io.ReadAll(io.LimitReader(f, (5<<20)+1))
		config, kind, decodeErr := image.DecodeConfig(bytes.NewReader(data))
		if err != nil || len(data) > 5<<20 || decodeErr != nil || (kind != "jpeg" && kind != "png") || config.Width*config.Height > 32000000 {
			return c.String(400, "Use PNG ou JPEG de até 5 MB e 32 megapixels.")
		}
		edit.Profile.Photo = data
		edit.KeepPhoto = false
	} else if !errors.Is(err, http.ErrMissingFile) {
		return echo.ErrBadRequest
	}
	err = d.Tags.Manager.Publish(req.Context(), owner(c), c.Param("id"), edit)
	if errors.Is(err, tags.ErrConflict) {
		return c.String(409, err.Error())
	}
	if errors.Is(err, tags.ErrInvalid) {
		return c.String(400, err.Error())
	}
	if err != nil {
		return err
	}
	return c.NoContent(204)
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
