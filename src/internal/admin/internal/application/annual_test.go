package application

import (
	"context"
	"github.com/w-brunette/ptag/src/internal/admin/api"
	"github.com/w-brunette/ptag/src/internal/admin/internal/repository"
	"testing"
)

type annualOrders struct {
	repository.Orders
	created []api.Order
}

func (o *annualOrders) CreateOrder(_ context.Context, order api.Order) error {
	o.created = append(o.created, order)
	return nil
}
func TestAnnualSubscription(t *testing.T) {
	orders := &annualOrders{}
	service := Service{orders: orders}
	for _, period := range []string{"mensal", "", "outro"} {
		if err := service.Subscribe(t.Context(), "owner", period); err != api.ErrInvalid {
			t.Fatal(period, err)
		}
	}
	if err := service.Subscribe(t.Context(), "owner", "anual"); err != nil {
		t.Fatal(err)
	}
	if len(orders.created) != 1 || orders.created[0].Months != 12 || orders.created[0].AmountCents != 5990 {
		t.Fatal(orders.created)
	}

	if err := service.Subscribe(t.Context(), "owner", "anual-plus"); err != nil {
		t.Fatal(err)
	}
	if len(orders.created) != 2 || orders.created[0].Plus || !orders.created[1].Plus || orders.created[1].Months != 12 || orders.created[1].AmountCents != 16900 {
		t.Fatal(orders.created)
	}
}
