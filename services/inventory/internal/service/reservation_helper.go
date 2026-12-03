package service

import (
	"context"

	"github.com/phuchoang2603/refurbished-marketplace/services/inventory/internal/database"

	"github.com/google/uuid"
)

type ReservationItemInput struct {
	ProductID uuid.UUID
	Quantity  int32
}

func reserveOrderItems(ctx context.Context, q *database.Queries, orderID uuid.UUID, items []ReservationItemInput) error {
	productIDs := make([]uuid.UUID, 0, len(items))
	for _, item := range items {
		productIDs = append(productIDs, item.ProductID)
	}

	inventories, err := q.GetInventoriesByProductIDsForUpdate(ctx, productIDs)
	if err != nil {
		return err
	}

	inventoryByProductID := make(map[uuid.UUID]database.Inventory, len(inventories))
	for _, inv := range inventories {
		inventoryByProductID[inv.ProductID] = inv
	}

	for _, item := range items {
		inv, ok := inventoryByProductID[item.ProductID]
		if !ok {
			return ErrInventoryNotFound
		}
		if inv.AvailableQty < item.Quantity {
			return ErrInsufficientStock
		}
	}

	for _, item := range items {
		if _, err := q.ReserveInventoryStock(ctx, database.ReserveInventoryStockParams{ProductID: item.ProductID, Quantity: item.Quantity}); err != nil {
			return err
		}
		if _, err := q.CreateInventoryReservation(ctx, database.CreateInventoryReservationParams{OrderID: orderID, ProductID: item.ProductID, Quantity: item.Quantity, Status: ReservationStatusReserved}); err != nil {
			return err
		}
	}

	return nil
}
