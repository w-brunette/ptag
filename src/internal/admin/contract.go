package admin

import "github.com/w-brunette/ptag/src/internal/admin/api"

var _ api.Service = Service{}

type Metrics = api.Metrics
type Customer = api.Customer
type Tag = api.Tag
type Payment = api.Payment
type Change = api.Change
type Details = api.Details
type CustomerReceipt = api.CustomerReceipt
type PaymentInput = api.PaymentInput
type Order = api.Order
type PixConfirmation = api.PixConfirmation
type TrialRequest = api.TrialRequest

var (
	ErrMissing  = api.ErrMissing
	ErrInvalid  = api.ErrInvalid
	ErrConflict = api.ErrConflict
)

const Monthly = api.Monthly
const Annual = api.Annual
