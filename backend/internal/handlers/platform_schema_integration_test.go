//go:build integration

package handlers

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
)

func requireOwnershipConflict(t *testing.T, err error) {
	t.Helper()
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != "23505" || pgErr.ConstraintName != "uq_platforms_owner_user_id" {
		t.Fatalf("expected the single-platform ownership constraint to reject the write, got %v", err)
	}
}

func seedPlatformOwners(t *testing.T, f *authFixture) (int64, int64) {
	t.Helper()
	var first, second int64
	for i, target := range []*int64{&first, &second} {
		err := f.db.QueryRow(t.Context(), "INSERT INTO users (email, username) VALUES ($1, $2) RETURNING id",
			fmt.Sprintf("owner%d@example.com", i), fmt.Sprintf("owner%d", i)).Scan(target)
		if err != nil {
			t.Fatal(err)
		}
	}
	return first, second
}

func TestPlatformOwnershipLimit(t *testing.T) {
	f := newAuthFixture(t)
	first, second := seedPlatformOwners(t, f)
	f.exec(t, "INSERT INTO platforms (owner_user_id, name, slug, is_public, status) VALUES ($1, 'First', 'first', false, 'inactive')", first)
	_, err := f.db.Exec(t.Context(), "INSERT INTO platforms (owner_user_id, name, slug) VALUES ($1, 'Second', 'second')", first)
	requireOwnershipConflict(t, err)
	// Other users can own their own platform; ownership and operator access are separate.
	f.exec(t, "INSERT INTO platforms (owner_user_id, name, slug) VALUES ($1, 'Other owner', 'other')", second)
	f.exec(t, "INSERT INTO rbac_roles (name, code, scope_type) VALUES ('Editor', 'platform_editor', 'platform')")
	f.exec(t, `INSERT INTO platform_operators (user_id, platform_id, role_id)
		SELECT $1, p.id, r.id FROM platforms p CROSS JOIN rbac_roles r WHERE p.slug='other' AND r.code='platform_editor'`, first)
	if f.count(t, "SELECT count(*) FROM platforms") != 2 || f.count(t, "SELECT count(*) FROM platform_operators WHERE user_id=$1", first) != 1 {
		t.Fatal("ownership limit affected another owner's platform or operator access")
	}
	// The constraint also protects changes to the owner of an existing platform.
	_, err = f.db.Exec(t.Context(), "UPDATE platforms SET owner_user_id=$1 WHERE owner_user_id=$2", first, second)
	requireOwnershipConflict(t, err)
}

func TestConcurrentPlatformCreationHasOneWinner(t *testing.T) {
	f := newAuthFixture(t)
	owner, _ := seedPlatformOwners(t, f)
	start := make(chan struct{})
	results := make(chan error, 2)
	for i := range 2 {
		go func() {
			<-start
			_, err := f.db.Exec(t.Context(), "INSERT INTO platforms (owner_user_id, name, slug) VALUES ($1, 'Concurrent platform', $2)", owner, fmt.Sprintf("concurrent-%d", i))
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
	if successes != 1 || f.count(t, "SELECT count(*) FROM platforms WHERE owner_user_id=$1", owner) != 1 {
		t.Fatal("concurrent creation did not preserve one platform per owner")
	}
}

func ownershipMigration(t *testing.T, direction string) string {
	t.Helper()
	_, source, _, _ := runtime.Caller(0)
	sql, err := os.ReadFile(filepath.Join(filepath.Dir(source), "../../migrations/000008_enforce_single_platform_owner."+direction+".sql"))
	if err != nil {
		t.Fatal(err)
	}
	return string(sql)
}

func TestPlatformOwnershipMigrationRollbackAndDuplicateData(t *testing.T) {
	f := newAuthFixture(t)
	owner, _ := seedPlatformOwners(t, f)
	f.exec(t, "INSERT INTO platforms (owner_user_id, name, slug) VALUES ($1, 'Original', 'original')", owner)
	f.exec(t, ownershipMigration(t, "down"))
	f.exec(t, "INSERT INTO platforms (owner_user_id, name, slug) VALUES ($1, 'Legacy duplicate', 'duplicate')", owner)
	// Upgrading legacy data fails without discarding either platform.
	_, err := f.db.Exec(t.Context(), ownershipMigration(t, "up"))
	requireOwnershipConflict(t, err)
	if f.count(t, "SELECT count(*) FROM platforms WHERE owner_user_id=$1", owner) != 2 {
		t.Fatal("failed upgrade changed existing platforms")
	}
	// Once the duplicate is resolved, the same migration succeeds and enforces the rule.
	f.exec(t, "DELETE FROM platforms WHERE slug='duplicate'")
	f.exec(t, ownershipMigration(t, "up"))
	_, err = f.db.Exec(t.Context(), "INSERT INTO platforms (owner_user_id, name, slug) VALUES ($1, 'Rejected', 'rejected')", owner)
	requireOwnershipConflict(t, err)
	if f.count(t, "SELECT count(*) FROM platforms WHERE owner_user_id=$1 AND slug='original'", owner) != 1 {
		t.Fatal("upgrade did not preserve the original platform")
	}
}
