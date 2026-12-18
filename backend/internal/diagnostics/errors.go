package diagnostics

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/puddle/v2"
)

// Error text and connection configurations can contain submitted values or
// credentials. Only classifications and database schema identifiers are allowed.
func errorAttributes(err error) []slog.Attr {
	attrs := []slog.Attr{slog.String("error_type", fmt.Sprintf("%T", err))}
	kind := "unknown"
	var databaseError *pgconn.PgError
	var connectError *pgconn.ConnectError
	var networkError net.Error
	switch {
	case errors.Is(err, context.Canceled):
		kind = "canceled"
	case errors.Is(err, context.DeadlineExceeded):
		kind = "timeout"
	case errors.Is(err, puddle.ErrClosedPool):
		kind = "pool_closed"
	case errors.As(err, &databaseError):
		kind = "postgresql"
		attrs = append(attrs,
			slog.String("db_code", databaseError.Code),
			slog.String("db_table", databaseError.TableName),
			slog.String("db_constraint", databaseError.ConstraintName),
		)
	case errors.As(err, &connectError):
		kind = "connection"
	case errors.As(err, &networkError):
		kind = "network"
		if networkError.Timeout() {
			kind = "timeout"
		}
	}
	return append(attrs, slog.String("error_kind", kind))
}
