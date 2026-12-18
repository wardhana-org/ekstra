package diagnostics

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/puddle/v2"
)

func TestSafeErrorAttributes(t *testing.T) {
	const secret = "password-token-submitted-secret"
	databaseError := &pgconn.PgError{
		Code: "23505", TableName: "users", ConstraintName: "users_email_key",
		Message: secret, Detail: secret, Hint: secret, InternalQuery: secret, Where: secret,
	}
	for _, tc := range []struct {
		name, kind string
		err        error
	}{
		{"PostgreSQL", "postgresql", databaseError},
		{"wrapped PostgreSQL", "postgresql", fmt.Errorf("%s: %w", secret, databaseError)},
		{"joined PostgreSQL", "postgresql", errors.Join(errors.New(secret), databaseError)},
		{"canceled", "canceled", fmt.Errorf("%s: %w", secret, context.Canceled)},
		{"timeout", "timeout", fmt.Errorf("%s: %w", secret, context.DeadlineExceeded)},
		{"closed pool", "pool_closed", fmt.Errorf("%s: %w", secret, puddle.ErrClosedPool)},
		{"connection", "connection", fmt.Errorf("%s: %w", secret, &pgconn.ConnectError{Config: &pgconn.Config{Password: secret, Host: secret}})},
		{"network", "network", &net.OpError{Op: "dial", Net: "tcp", Err: errors.New(secret)}},
		{"network timeout", "timeout", &net.DNSError{Err: secret, Name: secret, IsTimeout: true}},
		{"unknown", "unknown", errors.New(secret)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var output bytes.Buffer
			logger := slog.New(slog.NewJSONHandler(&output, nil))
			logger.LogAttrs(t.Context(), slog.LevelError, "failure", errorAttributes(tc.err)...)
			if strings.Contains(output.String(), secret) {
				t.Fatalf("secret leaked into diagnostic output: %s", output.String())
			}
			var record map[string]any
			if err := json.Unmarshal(output.Bytes(), &record); err != nil {
				t.Fatal(err)
			}
			if record["error_kind"] != tc.kind || record["error_type"] == "" {
				t.Fatalf("unexpected error attributes: %v", record)
			}
			if tc.kind == "postgresql" && (record["db_code"] != "23505" || record["db_table"] != "users" || record["db_constraint"] != "users_email_key") {
				t.Fatalf("database metadata missing: %v", record)
			}
		})
	}
}
