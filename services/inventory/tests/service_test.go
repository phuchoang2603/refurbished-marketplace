package tests

import (
	"database/sql"
	"testing"

	"github.com/phuchoang2603/refurbished-marketplace/services/inventory/internal/service"
	testpostgres "github.com/phuchoang2603/refurbished-marketplace/shared/testutil/postgres"

	"github.com/google/uuid"
)

func newInventoryService(t *testing.T) *service.Service {
	t.Helper()
	return service.New(newInventoryDB(t))
}

func newInventoryDB(t *testing.T) *sql.DB {
	t.Helper()
	db := testpostgres.SetupPostgresWithMigrations(
		t,
		testpostgres.Config{
			Database: "inventory_db",
			Username: "inventory_app",
			Password: "inventory_app_dev_password",
		},
		"../db/migrations",
	)
	return db
}

func TestValidateConfigDistinctKafkaGroups(t *testing.T) {
	cfg := service.LoadConfig()
	if cfg.KafkaGroupID == "" || cfg.ProductCreatedKafkaGroupID == "" || cfg.KafkaGroupID == cfg.ProductCreatedKafkaGroupID {
		t.Fatalf("groups = %q %q", cfg.KafkaGroupID, cfg.ProductCreatedKafkaGroupID)
	}
	if err := service.ValidateConfig(cfg); err != nil {
		t.Fatal(err)
	}
	cfg.ProductCreatedKafkaGroupID = cfg.KafkaGroupID
	if err := service.ValidateConfig(cfg); err == nil {
		t.Fatal("expected distinct kafka group error")
	}
}

func TestEnsureStockIsIdempotent(t *testing.T) {
	svc := newInventoryService(t)
	ctx := t.Context()
	productID := uuid.New()

	created, err := svc.EnsureStock(ctx, productID, 5)
	if err != nil {
		t.Fatalf("EnsureStock: %v", err)
	}
	if created.AvailableQty != 5 {
		t.Fatalf("available = %d, want 5", created.AvailableQty)
	}
	again, err := svc.EnsureStock(ctx, productID, 99)
	if err != nil {
		t.Fatalf("EnsureStock retry: %v", err)
	}
	if again.AvailableQty != 5 {
		t.Fatalf("idempotent available = %d, want 5", again.AvailableQty)
	}
}
