package access

import "github.com/w-brunette/ptag/src/internal/access/api"

var _ api.Service = Service{}

type LinkInfo = api.LinkInfo
type Customer = api.Customer

var (
	ErrName         = api.ErrName
	ErrInvalid      = api.ErrInvalid
	ErrTooManyLinks = api.ErrTooManyLinks
)
