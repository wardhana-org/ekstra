//go:build integration

package migrations_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/wardhana-org/ekstra/backend/internal/testutil"
)

func requireOwnershipConflict(t *testing.T, err error) {
	t.Helper()
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != "23505" || pgErr.ConstraintName != "uq_platforms_owner_user_id" {
		t.Fatalf("expected the single-platform ownership constraint to reject the write, got %v", err)
	}
}

func seedPlatformOwners(t *testing.T, database *pgxpool.Pool) (int64, int64) {
	t.Helper()
	var first, second int64
	for i, target := range []*int64{&first, &second} {
		err := database.QueryRow(t.Context(), "INSERT INTO users (email, username) VALUES ($1, $2) RETURNING id",
			fmt.Sprintf("owner%d@example.com", i), fmt.Sprintf("owner%d", i)).Scan(target)
		if err != nil {
			t.Fatal(err)
		}
	}
	return first, second
}

func TestPlatformOwnershipLimit(t *testing.T) {
	database := testutil.NewDatabase(t)
	first, second := seedPlatformOwners(t, database)
	execSchemaSQL(t, database, "INSERT INTO platforms (owner_user_id, name, slug, is_public, status) VALUES ($1, 'First', 'first', false, 'inactive')", first)
	_, err := database.Exec(t.Context(), "INSERT INTO platforms (owner_user_id, name, slug) VALUES ($1, 'Second', 'second')", first)
	requireOwnershipConflict(t, err)
	// Other users can own their own platform; ownership and operator access are separate.
	execSchemaSQL(t, database, "INSERT INTO platforms (owner_user_id, name, slug) VALUES ($1, 'Other owner', 'other')", second)
	execSchemaSQL(t, database, "INSERT INTO rbac_roles (name, code, scope_type) VALUES ('Editor', 'platform_editor', 'platform')")
	execSchemaSQL(t, database, `INSERT INTO platform_operators (user_id, platform_id, role_id)
		SELECT $1, p.id, r.id FROM platforms p CROSS JOIN rbac_roles r WHERE p.slug='other' AND r.code='platform_editor'`, first)
	if countSchemaRows(t, database, "SELECT count(*) FROM platforms") != 2 || countSchemaRows(t, database, "SELECT count(*) FROM platform_operators WHERE user_id=$1", first) != 1 {
		t.Fatal("ownership limit affected another owner's platform or operator access")
	}
	// The constraint also protects changes to the owner of an existing platform.
	_, err = database.Exec(t.Context(), "UPDATE platforms SET owner_user_id=$1 WHERE owner_user_id=$2", first, second)
	requireOwnershipConflict(t, err)
}

func TestConcurrentPlatformCreationHasOneWinner(t *testing.T) {
	database := testutil.NewDatabase(t)
	owner, _ := seedPlatformOwners(t, database)
	start := make(chan struct{})
	results := make(chan error, 2)
	for i := range 2 {
		go func() {
			<-start
			_, err := database.Exec(t.Context(), "INSERT INTO platforms (owner_user_id, name, slug) VALUES ($1, 'Concurrent platform', $2)", owner, fmt.Sprintf("concurrent-%d", i))
			results <- err
		}()
	}
	close(start)
	successes := 0
	for range 2 {
		if err := <-results; err == nil {
			successes++
		} else {
			requireOwnershipConflict(t, err)
		}
	}
	if successes != 1 || countSchemaRows(t, database, "SELECT count(*) FROM platforms WHERE owner_user_id=$1", owner) != 1 {
		t.Fatal("concurrent creation did not preserve one platform per owner")
	}
}

func ownershipMigration(t *testing.T, direction string) string {
	t.Helper()
	return testutil.MigrationSQL(t, "000008_enforce_single_platform_owner."+direction+".sql")
}

func TestPlatformOwnershipMigrationRollbackAndDuplicateData(t *testing.T) {
	database := testutil.NewDatabase(t)
	owner, _ := seedPlatformOwners(t, database)
	execSchemaSQL(t, database, "INSERT INTO platforms (owner_user_id, name, slug) VALUES ($1, 'Original', 'original')", owner)
	execSchemaSQL(t, database, ownershipMigration(t, "down"))
	execSchemaSQL(t, database, "INSERT INTO platforms (owner_user_id, name, slug) VALUES ($1, 'Legacy duplicate', 'duplicate')", owner)
	// Upgrading legacy data fails without discarding either platform.
	_, err := database.Exec(t.Context(), ownershipMigration(t, "up"))
	requireOwnershipConflict(t, err)
	if countSchemaRows(t, database, "SELECT count(*) FROM platforms WHERE owner_user_id=$1", owner) != 2 {
		t.Fatal("failed upgrade changed existing platforms")
	}
	// Once the duplicate is resolved, the same migration succeeds and enforces the rule.
	execSchemaSQL(t, database, "DELETE FROM platforms WHERE slug='duplicate'")
	execSchemaSQL(t, database, ownershipMigration(t, "up"))
	_, err = database.Exec(t.Context(), "INSERT INTO platforms (owner_user_id, name, slug) VALUES ($1, 'Rejected', 'rejected')", owner)
	requireOwnershipConflict(t, err)
	if countSchemaRows(t, database, "SELECT count(*) FROM platforms WHERE owner_user_id=$1 AND slug='original'", owner) != 1 {
		t.Fatal("upgrade did not preserve the original platform")
	}
}

func execSchemaSQL(t *testing.T, database *pgxpool.Pool, sql string, args ...any) {
	t.Helper()
	if _, err := database.Exec(t.Context(), sql, args...); err != nil {
		t.Fatal(err)
	}
}

func countSchemaRows(t *testing.T, database *pgxpool.Pool, sql string, args ...any) int {
	t.Helper()
	var count int
	if err := database.QueryRow(t.Context(), sql, args...).Scan(&count); err != nil {
		t.Fatal(err)
	}
	return count
}
