package service

import (
	"context"
	"time"

	"github.com/phuchoang2603/refurbished-marketplace/services/orders/internal/database"
	"github.com/phuchoang2603/refurbished-marketplace/shared/err/dberr"

	"github.com/google/uuid"
)

type OrderItemInput struct {
	ProductID      uuid.UUID
	Quantity       int32
	UnitPriceCents int64
}

type Order struct {
	ID          uuid.UUID
	BuyerUserID uuid.UUID
	MerchantID  uuid.UUID
	Status      string
	TotalCents  int64
	Items       []OrderItem
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type OrderItem struct {
	ID             uuid.UUID
	OrderID        uuid.UUID
	ProductID      uuid.UUID
	Quantity       int32
	UnitPriceCents int64
	LineTotalCents int64
	CreatedAt      time.Time
}

func (s *Service) GetOrderByID(ctx context.Context, id uuid.UUID) (Order, error) {
	if id == uuid.Nil {
		return Order{}, ErrOrderNotFound
	}

	got, err := s.queries.GetOrderByID(ctx, id)
	if err != nil {
		return Order{}, dberr.MapErrNoRows(err, ErrOrderNotFound)
	}

	orders, err := loadOrdersWithItems(ctx, s.queries, []Order{mapDBOrder(got)})
	if err != nil {
		return Order{}, err
	}
	if len(orders) == 0 {
		return Order{}, ErrOrderNotFound
	}
	return orders[0], nil
}

func (s *Service) ListOrdersByBuyer(ctx context.Context, buyerUserID uuid.UUID, limit, offset int32) ([]Order, error) {
	if buyerUserID == uuid.Nil {
		return nil, ErrInvalidBuyerID
	}
	if err := validateListPagination(limit, offset); err != nil {
		return nil, err
	}

	rows, err := s.queries.ListOrdersByBuyer(ctx, database.ListOrdersByBuyerParams{BuyerUserID: buyerUserID, Limit: limit, Offset: offset})
	if err != nil {
		return nil, err
	}

	orders := make([]Order, 0, len(rows))
	for _, row := range rows {
		orders = append(orders, mapDBOrder(row))
	}
	return loadOrdersWithItems(ctx, s.queries, orders)
}
