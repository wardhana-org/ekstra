//go:build integration

// Package testutil provisions disposable, migrated databases for integration tests.
package testutil

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// NewDatabase creates an independently owned database and removes it in Cleanup.
// A schema alone cannot isolate migrations that inspect database-wide catalogs.
func NewDatabase(t *testing.T) *pgxpool.Pool {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Fatal("TEST_DATABASE_URL is required; use the isolated test runner")
	}
	config, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatal("invalid test database configuration")
	}
	if !strings.HasPrefix(config.ConnConfig.Database, "ekstra_auth_test_") {
		t.Fatal("integration database name must start with ekstra_auth_test_")
	}
	config.ConnConfig.ConnectTimeout = 5 * time.Second
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	admin, err := pgxpool.NewWithConfig(ctx, config.Copy())
	if err != nil {
		t.Fatal("open test database connection: ", err)
	}
	t.Cleanup(admin.Close)

	var suffix [8]byte
	if _, err := rand.Read(suffix[:]); err != nil {
		t.Fatal(err)
	}
	databaseName := "ekstra_auth_test_fixture_" + hex.EncodeToString(suffix[:])
	identifier := pgx.Identifier{databaseName}.Sanitize()
	if _, err := admin.Exec(ctx, "CREATE DATABASE "+identifier); err != nil {
		t.Fatal("create isolated test database (test role needs CREATEDB): ", err)
	}
	t.Cleanup(func() {
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if _, err := admin.Exec(cleanupCtx, "DROP DATABASE "+identifier+" WITH (FORCE)"); err != nil {
			t.Errorf("remove isolated test database: %v", err)
		}
	})

	config.ConnConfig.Database = databaseName
	config.ConnConfig.RuntimeParams["search_path"] = "public"
	config.ConnConfig.RuntimeParams["statement_timeout"] = "10000"
	database, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		t.Fatal(err)
	}
	// Cleanup is last-in-first-out: close the pool before dropping its database.
	t.Cleanup(database.Close)
	files, err := filepath.Glob(filepath.Join(migrationsDirectory(), "*.up.sql"))
	if err != nil || len(files) == 0 {
		t.Fatal("cannot find test migrations")
	}
	for _, file := range files {
		if _, err := database.Exec(ctx, MigrationSQL(t, filepath.Base(file))); err != nil {
			t.Fatalf("apply %s: %v", filepath.Base(file), err)
		}
	}
	return database
}

func MigrationSQL(t *testing.T, filename string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(migrationsDirectory(), filename))
	if err != nil {
		t.Fatal("read migration: ", err)
	}
	return string(data)
}

func migrationsDirectory() string {
	_, source, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(source), "../../migrations")
}
