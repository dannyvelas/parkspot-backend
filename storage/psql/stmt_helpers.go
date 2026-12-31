package psql

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/Masterminds/squirrel"
	"github.com/dannyvelas/parkspot-backend/storage"
	"github.com/lib/pq"
)

var stmtBuilder = squirrel.StatementBuilder.PlaceholderFormat(squirrel.Dollar)

// sqlHandle is satisfied by both *sqlx.DB and *sqlx.Tx, so it can be a driver outside of a txn or the txn itself
type sqlHandle interface {
	Get(dest any, query string, args ...any) error
	Select(dest any, query string, args ...any) error
	Exec(query string, args ...any) (sql.Result, error)
}

func orderByID(reversed bool) string {
	if reversed {
		return "id DESC"
	}
	return "id ASC"
}

// applyPage applies ordering and pagination to selector
func applyPage(selector squirrel.SelectBuilder, page storage.Page, orderBy string) squirrel.SelectBuilder {
	selector = selector.OrderBy(orderBy)
	if page.Limit > 0 {
		selector = selector.Limit(uint64(page.Limit))
	}
	return selector.Offset(uint64(page.Offset))
}

// scanReturning executes an INSERT/UPDATE ... RETURNING query and scans its single row into T, translating errors
func scanReturning[T any](g sqlHandle, query string, args []any, resource string, notFoundOnNoRows bool) (T, error) {
	var row T
	if err := g.Get(&row, query, args...); err == sql.ErrNoRows && notFoundOnNoRows {
		return row, storage.NewNotFound(resource)
	} else if translated, ok := asConstraintViolation(err); ok {
		return row, translated
	} else if err != nil {
		return row, fmt.Errorf("%w: %v", storage.ErrDBExec, err)
	}
	return row, nil
}

func asConstraintViolation(err error) (translated error, ok bool) {
	var pqErr *pq.Error
	if !errors.As(err, &pqErr) {
		return nil, false
	}

	switch pqErr.Code.Name() {
	case "foreign_key_violation":
		return storage.NewReferenceNotFound(pqErr.Constraint), true
	case "unique_violation":
		return storage.NewAlreadyExists(pqErr.Constraint), true
	default:
		return nil, false
	}
}
