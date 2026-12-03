package tests

import (
	"database/sql"
	"testing"

	"github.com/phuchoang2603/refurbished-marketplace/services/orders/internal/service"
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
