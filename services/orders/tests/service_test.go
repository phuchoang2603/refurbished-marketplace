package tests

import (
	"database/sql"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/phuchoang2603/refurbished-marketplace/services/orders/internal/service"
	checkoutv1 "github.com/phuchoang2603/refurbished-marketplace/shared/proto/checkout/v1"
	testpostgres "github.com/phuchoang2603/refurbished-marketplace/shared/testutil/postgres"
)

func newOrdersService(t *testing.T) *service.Service {
	t.Helper()
	svc, _ := newOrdersServiceWithDB(t)
	return svc
}

func newOrdersServiceWithDB(t *testing.T) (*service.Service, *sql.DB) {
	t.Helper()
	db := testpostgres.SetupPostgresWithMigrations(
		t,
		testpostgres.Config{
			Database: "orders_db",
			Username: "orders_app",
			Password: "orders_app_dev_password",
		},
		"../db/migrations",
	)

	return service.New(db), db
}

func TestListOrdersByBuyerIsScopedAndPaginated(t *testing.T) {
	svc := newOrdersService(t)
	ctx := t.Context()
	buyerID, otherBuyerID, merchantID := uuid.New(), uuid.New(), uuid.New()
	for _, buyer := range []uuid.UUID{buyerID, buyerID, otherBuyerID} {
		checkoutID, orderID := uuid.NewString(), uuid.NewString()
		operationID := uuid.NewSHA1(uuid.MustParse(checkoutID), []byte("prepare")).String()
		prepare := &checkoutv1.PrepareCheckout{
			BuyerUserId: buyer.String(), MerchantId: merchantID.String(), Currency: "USD", TotalCents: 2500,
			Items: []*checkoutv1.CheckoutLine{{ProductId: uuid.NewString(), Name: "Laptop", Quantity: 1, UnitPriceCents: 2500}},
		}
		if err := svc.HandleCheckoutCommand(ctx, checkoutOrderRecord(t, checkoutID, orderID, operationID, uuid.NewString(), prepare)); err != nil {
			t.Fatalf("prepare order: %v", err)
		}
	}

	list, err := svc.ListOrdersByBuyer(ctx, buyerID, 20, 0)
	if err != nil {
		t.Fatalf("list orders: %v", err)
	}
	if len(list) != 2 {
		t.Fatalf("expected 2 orders for buyer, got %d", len(list))
	}
	for _, order := range list {
		if order.BuyerUserID != buyerID {
			t.Fatalf("list returned order for buyer %s", order.BuyerUserID)
		}
	}

	page, err := svc.ListOrdersByBuyer(ctx, buyerID, 1, 1)
	if err != nil {
		t.Fatalf("list second page: %v", err)
	}
	if len(page) != 1 {
		t.Fatalf("expected 1 order on second page, got %d", len(page))
	}

	if _, err := svc.ListOrdersByBuyer(ctx, uuid.Nil, 10, 0); !errors.Is(err, service.ErrInvalidBuyerID) {
		t.Fatalf("expected ErrInvalidBuyerID, got %v", err)
	}
	if _, err := svc.ListOrdersByBuyer(ctx, buyerID, 0, 0); !errors.Is(err, service.ErrInvalidPagination) {
		t.Fatalf("expected ErrInvalidPagination, got %v", err)
	}
}
