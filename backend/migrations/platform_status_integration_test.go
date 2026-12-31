//go:build integration

package migrations_test

import (
	"testing"

	"github.com/wardhana-org/ekstra/backend/internal/testutil"
)

func TestPlatformStatusConstraintAndMigrationValidation(t *testing.T) {
	db := testutil.NewDatabase(t)
	owner, _ := seedPlatformOwners(t, db)
	execSchemaSQL(t, db, "INSERT INTO platforms(owner_user_id,name,slug) VALUES ($1,'Studio','studio')", owner)
	for _, status := range []string{"active", "inactive"} {
		execSchemaSQL(t, db, "UPDATE platforms SET status=$1", status)
	}
	for _, status := range []string{"suspended", "unknown", ""} {
		if _, err := db.Exec(t.Context(), "UPDATE platforms SET status=$1", status); err == nil {
			t.Fatal("invalid status accepted")
		}
	}
	execSchemaSQL(t, db, testutil.MigrationSQL(t, "000009_enforce_platform_status.down.sql"))
	execSchemaSQL(t, db, "UPDATE platforms SET status='legacy'")
	if _, err := db.Exec(t.Context(), testutil.MigrationSQL(t, "000009_enforce_platform_status.up.sql")); err == nil {
		t.Fatal("migration silently accepted unsupported existing status")
	}
	if countSchemaRows(t, db, "SELECT count(*) FROM platforms WHERE status='legacy'") != 1 {
		t.Fatal("migration converted data")
	}
	execSchemaSQL(t, db, "UPDATE platforms SET status='inactive'")
	execSchemaSQL(t, db, testutil.MigrationSQL(t, "000009_enforce_platform_status.up.sql"))
	execSchemaSQL(t, db, testutil.MigrationSQL(t, "000010_create_draft_creation_requests.down.sql"))
	execSchemaSQL(t, db, testutil.MigrationSQL(t, "000010_create_draft_creation_requests.up.sql"))
	if countSchemaRows(t, db, "SELECT count(*) FROM content_draft_creation_requests") != 0 {
		t.Fatal("migration round trip created request data")
	}
}
