//go:build integration

package testutil

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestDatabaseIsolation(t *testing.T) {
	first := NewDatabase(t)
	second := NewDatabase(t)
	if _, err := first.Exec(t.Context(), "INSERT INTO users (email, username) VALUES ('isolated@example.com', 'isolated')"); err != nil {
		t.Fatal(err)
	}
	var count int
	if err := second.QueryRow(t.Context(), "SELECT count(*) FROM users").Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatal("test databases share fixture data")
	}
	// Migration 000003 checks database-wide constraint names. Both fixtures must
	// receive their own constraints even while the other database still exists.
	for _, database := range []*pgxpool.Pool{first, second} {
		if err := database.QueryRow(t.Context(), "SELECT count(*) FROM pg_constraint WHERE conname='chk_auth_tokens_refresh_generation'").Scan(&count); err != nil {
			t.Fatal(err)
		}
		if count != 1 {
			t.Fatal("migration catalog checks leaked between fixtures")
		}
	}
}

func TestDatabaseCleanupAfterFailure(t *testing.T) {
	const probeEnvironment = "EKSTRA_TEST_DATABASE_FAILURE_PROBE"
	const databaseMarker = "fixture-database="
	if os.Getenv(probeEnvironment) == "1" {
		database := NewDatabase(t)
		var name string
		if err := database.QueryRow(t.Context(), "SELECT current_database()").Scan(&name); err != nil {
			t.Fatal(err)
		}
		t.Log(databaseMarker + name)
		t.Fatal("deliberate fixture failure")
	}

	// Run an intentionally failing test in a subprocess; its cleanup must remove
	// the database before the parent process observes the expected failure.
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	command := exec.CommandContext(t.Context(), executable, "-test.run=^TestDatabaseCleanupAfterFailure$", "-test.v")
	command.Env = append(os.Environ(), probeEnvironment+"=1")
	output, err := command.CombinedOutput()
	var exitError *exec.ExitError
	if !errors.As(err, &exitError) || !bytes.Contains(output, []byte("deliberate fixture failure")) {
		t.Fatalf("expected the cleanup probe to fail deliberately: %v\n%s", err, output)
	}
	var databaseName string
	for _, line := range strings.Split(string(output), "\n") {
		if _, name, found := strings.Cut(line, databaseMarker); found {
			databaseName = strings.TrimSpace(name)
		}
	}
	if !strings.HasPrefix(databaseName, "ekstra_auth_test_fixture_") {
		t.Fatal("cleanup probe did not report its test database")
	}
	admin, err := pgxpool.New(t.Context(), os.Getenv("TEST_DATABASE_URL"))
	if err != nil {
		t.Fatal(err)
	}
	defer admin.Close()
	var count int
	if err := admin.QueryRow(t.Context(), "SELECT count(*) FROM pg_database WHERE datname=$1", databaseName).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatal("failed test left its database behind")
	}
}
