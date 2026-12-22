package web

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"
	_ "time/tzdata"

	"github.com/labstack/echo/v4"
	"github.com/w-brunette/ptag/src/internal/tags"
)

var saoPaulo = func() *time.Location {
	zone, err := time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		panic(err)
	}
	return zone
}()

func loanTime(t time.Time) string { return t.In(saoPaulo).Format("02/01/2006 15:04") }

func (d Digital) loanLogin(c echo.Context) error {
	if c.Request().Method == http.MethodGet && c.Path() == "/minhas/:id/retiradas" && tags.ValidID(c.Param("id")) {
		cookie := d.sessionCookie(c.Param("id"), 900)
		cookie.Name = "ptag_loan"
		c.SetCookie(cookie)
	}
	return c.Redirect(http.StatusSeeOther, "/entrar")
}

func (d Digital) loans(c echo.Context) error {
	id := c.Param("id")
	status := http.StatusOK
	var msg string
	var input tags.Movement
	if c.Request().Method == http.MethodPost {
		req := c.Request()
		req.Body = http.MaxBytesReader(c.Response(), req.Body, 8<<10)
		if err := req.ParseForm(); err != nil {
			return echo.ErrBadRequest
		}
		form := req.PostForm
		input = tags.Movement{Action: form.Get("acao"), Borrower: form.Get("responsavel"), Destination: form.Get("destino"), DueOn: form.Get("prazo")}
		if input.Action == "retirar" || input.Action == "devolver" {
			n, err := strconv.ParseInt(form.Get("versao"), 10, 64)
			if err != nil {
				return echo.ErrBadRequest
			}
			input.LastID = n
		}
		err := d.Tags.Manager.Move(req.Context(), owner(c), id, input)
		switch {
		case err == nil:
			return c.Redirect(http.StatusSeeOther, "/minhas/"+id+"/retiradas")
		case errors.Is(err, tags.ErrInvalid):
			status = http.StatusUnprocessableEntity
			msg = "Informe quem levou o item e confira o destino e a data. A previsão deve ser hoje ou uma data futura."
		case errors.Is(err, tags.ErrConflict):
			status = http.StatusConflict
			msg = "A movimentação não foi registrada. Confira a situação atual do item abaixo."
			input = tags.Movement{}
		default:
			return err
		}
	}
	ledger, err := d.Tags.Manager.Ledger(c.Request().Context(), owner(c), id)
	if err != nil {
		return err
	}
	return render(c, status, "page.html", view{Account: accountView{Screen: "loans", Ledger: ledger, Movement: input, Message: msg, Today: time.Now().In(saoPaulo).Format("2006-01-02")}})
}

func (d Digital) loanDestination(c echo.Context) string {
	cookie, err := c.Cookie("ptag_loan")
	if err != nil {
		return ""
	}
	cleared := d.sessionCookie("", -1)
	cleared.Name = "ptag_loan"
	c.SetCookie(cleared)
	if !tags.ValidID(cookie.Value) {
		return ""
	}
	return "/minhas/" + strings.ToLower(cookie.Value) + "/retiradas"
}
