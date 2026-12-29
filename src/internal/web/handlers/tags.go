package handlers

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/labstack/echo/v4"
	"github.com/w-brunette/ptag/src/internal/web/views"
	tags "github.com/w-brunette/ptag/src/tags/api"
)

func (d Digital) currentPhoto(c echo.Context) error {
	data, err := d.Tags.CurrentPhoto(c.Request().Context(), owner(c), c.Param("id"))
	if err != nil {
		return err
	}
	kind := http.DetectContentType(data)
	if kind != "image/jpeg" && kind != "image/png" {
		return echo.ErrNotFound
	}
	c.Response().Header().Set("Cache-Control", "private, no-store")
	return c.Blob(http.StatusOK, kind, data)
}

func (d Digital) details(c echo.Context) error {
	tag, err := d.Tags.Details(c.Request().Context(), owner(c), c.Param("id"))
	if err != nil {
		return err
	}
	if strings.HasSuffix(c.Path(), "/editar") {
		return c.Render(200, "tags/editor", views.Editor{Tag: tag, Model: tag.Model})
	}
	var activity tags.Activity
	if tag.Plan.Active {
		activity, err = d.Tags.Activity(c.Request().Context(), owner(c), tag.PublicID)
		if err != nil {
			return err
		}
	}
	return c.Render(200, "tags/detail", views.NewDetail(tag, d.Origin+"/t/"+tag.PublicID, activity))
}
func (d Digital) qr(c echo.Context) error {
	id := c.Param("id")
	tag, err := d.Tags.Details(c.Request().Context(), owner(c), id)
	if err != nil {
		return err
	}
	pdf := strings.HasSuffix(c.Path(), "/etiquetas.pdf")
	if pdf && !tag.Plan.Active {
		return c.String(http.StatusForbidden, "As etiquetas em PDF estão disponíveis nos planos Proteção e Proteção Plus.")
	}
	png, err := d.Documents.QRCode(d.Origin+"/t/"+id, 768)
	if err != nil {
		return err
	}
	if pdf {
		data, err := d.Documents.LabelSheet(png, id)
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
	const maxMultipartBytes = 6 << 20
	if err := req.ParseMultipartForm(maxMultipartBytes); err != nil {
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
		data, err := io.ReadAll(io.LimitReader(f, maxMultipartBytes+1))
		if err != nil || len(data) == 0 {
			return c.String(400, tags.ErrPhoto.Error())
		}
		edit.Profile.Photo = data
		edit.KeepPhoto = false
	} else if !errors.Is(err, http.ErrMissingFile) {
		return echo.ErrBadRequest
	}
	err = d.Tags.Publish(req.Context(), owner(c), c.Param("id"), edit)
	if errors.Is(err, tags.ErrConflict) {
		return c.String(409, err.Error())
	}
	if errors.Is(err, tags.ErrFieldLimit) || errors.Is(err, tags.ErrPublicFields) || errors.Is(err, tags.ErrInvalid) || errors.Is(err, tags.ErrPhoto) {
		return c.String(400, err.Error())
	}
	if err != nil {
		return err
	}
	return c.NoContent(204)
}
