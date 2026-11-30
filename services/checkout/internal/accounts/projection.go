package accounts

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/phuchoang2603/refurbished-marketplace/services/checkout/internal/database"
	"github.com/phuchoang2603/refurbished-marketplace/shared/messaging"
	"github.com/twmb/franz-go/pkg/kgo"
)

var ErrCheckpointChanged = errors.New("account projection checkpoint changed; restart the projection")

type Projection struct {
	db      *sql.DB
	queries *database.Queries
}

type accountFact struct {
	userID    uuid.UUID
	createdAt time.Time
}

func New(db *sql.DB) *Projection {
	return &Projection{db: db, queries: database.New(db)}
}

func (p *Projection) CreatedAt(ctx context.Context, ids ...string) ([]time.Time, error) {
	times := make([]time.Time, len(ids))
	for i, id := range ids {
		userID, err := uuid.Parse(id)
		if err != nil {
			return nil, fmt.Errorf("parse account id: %w", err)
		}
		created, err := p.queries.GetAccountCreatedAt(ctx, userID)
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("account not projected yet")
		}
		if err != nil {
			return nil, fmt.Errorf("read account projection: %w", err)
		}
		times[i] = created.UTC()
	}
	return times, nil
}

func (p *Projection) nextOffset(ctx context.Context) (int64, error) {
	offset, err := p.queries.GetAccountProjectionOffset(ctx)
	if err != nil {
		return 0, fmt.Errorf("read account projection checkpoint: %w", err)
	}
	return offset, nil
}

func (p *Projection) apply(ctx context.Context, expected int64, records []*kgo.Record) (int64, error) {
	if len(records) == 0 {
		return expected, nil
	}
	facts := make([]accountFact, 0, len(records))
	next := expected
	for _, record := range records {
		if record.Topic != messaging.EventTypeAccountCreated || record.Partition != 0 || record.Offset < next {
			return expected, errors.New("invalid account event position")
		}
		var event messaging.AccountCreated
		if err := json.Unmarshal(record.Value, &event); err != nil {
			return expected, fmt.Errorf("decode account event: %w", err)
		}
		id, err := uuid.Parse(event.UserID)
		if err != nil || id == uuid.Nil || id.String() != event.UserID || event.CreatedAt.IsZero() {
			return expected, errors.New("invalid account facts")
		}
		facts = append(facts, accountFact{userID: id, createdAt: event.CreatedAt.UTC()})
		next = record.Offset + 1
	}

	tx, err := p.db.BeginTx(ctx, nil)
	if err != nil {
		return expected, fmt.Errorf("begin account projection: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	queries := p.queries.WithTx(tx)
	for _, fact := range facts {
		if err := queries.UpsertAccountCreated(ctx, database.UpsertAccountCreatedParams{UserID: fact.userID, CreatedAt: fact.createdAt}); err != nil {
			return expected, fmt.Errorf("persist account projection: %w", err)
		}
	}
	applied, err := queries.AdvanceAccountProjection(ctx, database.AdvanceAccountProjectionParams{NextOffset: next, ExpectedOffset: expected})
	if err != nil {
		return expected, fmt.Errorf("advance account projection: %w", err)
	}
	if applied != 1 {
		return expected, ErrCheckpointChanged
	}
	if err := tx.Commit(); err != nil {
		return expected, fmt.Errorf("commit account projection: %w", err)
	}
	return next, nil
}

func (p *Projection) Run(ctx context.Context, brokers []string) error {
	next, err := p.nextOffset(ctx)
	if err != nil {
		return err
	}
	client, err := kgo.NewClient(
		kgo.SeedBrokers(brokers...),
		kgo.ConsumePartitions(map[string]map[int32]kgo.Offset{
			messaging.EventTypeAccountCreated: {0: kgo.NewOffset().At(next)},
		}),
		kgo.ConsumeResetOffset(kgo.NewOffset().AtStart()),
	)
	if err != nil {
		return err
	}
	defer client.Close()
	for ctx.Err() == nil {
		stored, err := p.nextOffset(ctx)
		if err != nil {
			return err
		}
		if stored != next {
			return ErrCheckpointChanged
		}
		pollCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
		fetches := client.PollRecords(pollCtx, 500)
		cancel()
		if err := fetches.Err(); err != nil && !errors.Is(err, context.DeadlineExceeded) {
			return err
		}
		next, err = p.apply(ctx, next, fetches.Records())
		if err != nil {
			return err
		}
	}
	return ctx.Err()
}
