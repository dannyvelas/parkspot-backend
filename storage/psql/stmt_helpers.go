package psql

import (
	"errors"

	"github.com/Masterminds/squirrel"
	"github.com/dannyvelas/parkspot-backend/storage"
	"github.com/lib/pq"
)

var stmtBuilder = squirrel.StatementBuilder.PlaceholderFormat(squirrel.Dollar)

// sqlGetter is satisfied by both *sqlx.DB and *sqlx.Tx, so it can be a driver outside of a txn
// or the txn itself
type sqlGetter interface {
	Get(dest any, query string, args ...any) error
}

func orderByID(reversed bool) string {
	if reversed {
		return "id DESC"
	}
	return "id ASC"
}

// applyPage applies ordering and pagination to selector. Every repo's SelectWhere
// uses this; orderBy is explicit per call site since not every repo orders by id
// (resident_repo.go orders by first_name, ignoring page.Reversed).
func applyPage(selector squirrel.SelectBuilder, page storage.Page, orderBy string) squirrel.SelectBuilder {
	selector = selector.OrderBy(orderBy)
	if page.Limit > 0 {
		selector = selector.Limit(uint64(page.Limit))
	}
	return selector.Offset(uint64(page.Offset))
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
