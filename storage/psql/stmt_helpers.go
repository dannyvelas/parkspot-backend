package psql

import (
	"github.com/Masterminds/squirrel"
)

var stmtBuilder = squirrel.StatementBuilder.PlaceholderFormat(squirrel.Dollar)

func orderByID(reversed bool) string {
	if reversed {
		return "id DESC"
	}
	return "id ASC"
}
