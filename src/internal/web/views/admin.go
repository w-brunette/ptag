package views

import admin "github.com/w-brunette/ptag/src/internal/admin/api"

type Alerts struct{ Problem, Notice string }

type Pager struct {
	Alerts
	Previous, Next string
	Page           int
}

type AdminDashboard struct {
	Alerts
	Metrics admin.Metrics
	Orders  []admin.Order
}

type Customers struct {
	Pager
	Search, Filter string
	Customers      []admin.Customer
}

type Trials struct {
	Pager
	Trials []admin.TrialRequest
}

type Orders struct {
	Pager
	Today, Filter string
	Orders        []admin.Order
}

type Receipts struct {
	Pager
	Start, End, Search string
	Revenue            int64
	Receipts           []admin.CustomerReceipt
}

type Payments struct {
	Pager
	Month    string
	Metrics  admin.Metrics
	Payments []admin.Payment
}

type CustomerDetail struct {
	Alerts
	Today  string
	Detail admin.Details
}
