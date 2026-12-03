package database

import (
	"context"

	"github.com/google/uuid"
)

const lockInventoryReservationOrder = `SELECT pg_advisory_xact_lock(hashtext($1::text), 1)`

func (q *Queries) LockInventoryReservationOrder(ctx context.Context, orderID uuid.UUID) error {
	_, err := q.db.ExecContext(ctx, lockInventoryReservationOrder, orderID.String())
	return err
}
