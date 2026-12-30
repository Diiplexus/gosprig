package db

import (
	"context"
	"os"
	"testing"
	"time"
)

func TestMigrateAndPing(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		dsn = "postgres://gosprig:gosprig@127.0.0.1:5432/gosprig_test?sslmode=disable"
	}
	sqlDB, err := Open(dsn)
	if err != nil {
		t.Skipf("postgres unavailable: %v", err)
	}
	defer sqlDB.Close()

	if err := Migrate(sqlDB); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := Ping(ctx, sqlDB); err != nil {
		t.Fatal(err)
	}
}
