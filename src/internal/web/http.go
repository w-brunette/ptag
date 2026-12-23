package web

import (
	"github.com/labstack/echo/v4"
	"github.com/w-brunette/ptag/src/internal/web/handlers"
	tags "github.com/w-brunette/ptag/src/tags/api"
)

func Register(e *echo.Echo, service tags.Service) {
	e.Renderer = pages
	handlers.Register(e, service)
}

type Digital handlers.Digital

func (d Digital) Register(e *echo.Echo) {
	e.Renderer = pages
	handlers.Digital(d).Register(e)
}
