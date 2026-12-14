package psql

import (
	"github.com/Masterminds/squirrel"
	"github.com/dannyvelas/parkspot-backend/storage"
)

var stmtBuilder = squirrel.StatementBuilder.PlaceholderFormat(squirrel.Dollar)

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
