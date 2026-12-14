package psql

import (
	"database/sql"
	"fmt"
	"strings"

	"github.com/Masterminds/squirrel"
	"github.com/dannyvelas/parkspot-backend/models"
	"github.com/dannyvelas/parkspot-backend/storage"
	"github.com/jmoiron/sqlx"
)

type VisitorRepo struct {
	driver        *sqlx.DB
	visitorSelect squirrel.SelectBuilder
	countSelect   squirrel.SelectBuilder
}

func NewVisitorRepo(driver *sqlx.DB) storage.VisitorRepo {
	visitorSelect := stmtBuilder.Select(
		"id",
		"resident_id",
		"first_name",
		"last_name",
		"relationship",
		"access_start",
		"access_end",
	).From("visitor")
	countSelect := stmtBuilder.Select("count(*)").From("visitor")

	return VisitorRepo{
		driver:        driver,
		visitorSelect: visitorSelect,
		countSelect:   countSelect,
	}
}

func (visitorRepo VisitorRepo) SelectWhere(visitorFilter models.VisitorFilter, page storage.Page) ([]models.Visitor, error) {
	selector, err := applyVisitorFilter(visitorRepo.visitorSelect, visitorFilter)
	if err != nil {
		return nil, fmt.Errorf("visitor_repo.SelectWhere: %w", err)
	}
	selector = selector.OrderBy(orderByID(page.Reversed))
	if page.Limit > 0 {
		selector = selector.Limit(uint64(page.Limit))
	}
	selector = selector.Offset(uint64(page.Offset))

	query, args, err := selector.ToSql()
	if err != nil {
		return nil, fmt.Errorf("visitor_repo.SelectWhere: %w: %v", storage.ErrDBBuildingQuery, err)
	}

	visitors := visitorSlice{}
	err = visitorRepo.driver.Select(&visitors, query, args...)
	if err != nil {
		return nil, fmt.Errorf("visitor_repo.SelectWhere: %w: %v", storage.ErrDBQuery, err)
	}

	return visitors.toModels(), nil
}

func (visitorRepo VisitorRepo) SelectCountWhere(visitorFilter models.VisitorFilter) (int, error) {
	selector, err := applyVisitorFilter(visitorRepo.countSelect, visitorFilter)
	if err != nil {
		return 0, fmt.Errorf("visitor_repo.SelectCountWhere: %w", err)
	}

	query, args, err := selector.ToSql()
	if err != nil {
		return 0, fmt.Errorf("visitor_repo.SelectCountWhere: %w: %v", storage.ErrDBBuildingQuery, err)
	}

	var totalAmount int
	err = visitorRepo.driver.Get(&totalAmount, query, args...)
	if err != nil {
		return 0, fmt.Errorf("visitor_repo.SelectCountWhere: %w: %v", storage.ErrDBQuery, err)
	}

	return totalAmount, nil
}

// applyVisitorFilter does the entire VisitorFilter -> WHERE translation: equality fields AND search/status.
func applyVisitorFilter(selector squirrel.SelectBuilder, f models.VisitorFilter) (squirrel.SelectBuilder, error) {
	selector = selector.Where(visitorFilterToEq(f))

	if f.Search != "" {
		selector = selector.Where(visitorSearchAsSQL(f.Search))
	}

	statusSQL, err := visitorStatusAsSQL(f.Status)
	if err != nil {
		return selector, err
	}
	if statusSQL != nil {
		selector = selector.Where(statusSQL)
	}

	return selector, nil
}

func (visitorRepo VisitorRepo) Create(desiredVisitor models.Visitor) (string, error) {
	query, args, err := stmtBuilder.
		Insert("visitor").
		SetMap(squirrel.Eq{
			"resident_id":  desiredVisitor.ResidentID,
			"first_name":   desiredVisitor.FirstName,
			"last_name":    desiredVisitor.LastName,
			"relationship": desiredVisitor.Relationship,
			"access_start": desiredVisitor.AccessStart.Unix(),
			"access_end":   desiredVisitor.AccessEnd.Unix(),
		}).
		Suffix("RETURNING visitor.id").
		ToSql()
	if err != nil {
		return "", fmt.Errorf("visitor_repo.Create: %w: %v", storage.ErrDBBuildingQuery, err)
	}

	var visitorID string
	err = visitorRepo.driver.Get(&visitorID, query, args...)
	if err != nil {
		return "", fmt.Errorf("visitor_repo.Create: %w: %v", storage.ErrDBExec, err)
	}

	return visitorID, nil
}

func (visitorRepo VisitorRepo) Delete(visitorID string) error {
	const query = `DELETE FROM visitor WHERE id = $1`

	res, err := visitorRepo.driver.Exec(query, visitorID)
	if err != nil {
		return fmt.Errorf("visitor_repo.Delete: %w: %v", storage.ErrDBExec, err)
	}

	if rowsAffected, err := res.RowsAffected(); err != nil {
		return fmt.Errorf("visitor_repo.Delete: %w: %v", storage.ErrDBGetRowsAffected, err)
	} else if rowsAffected == 0 {
		return fmt.Errorf("visitor_repo.Delete: %w", storage.NewNotFound("visitor"))
	}

	return nil
}

func (visitorRepo VisitorRepo) GetOne(visitorID string) (models.Visitor, error) {
	query, args, err := visitorRepo.visitorSelect.Where("visitor.id = $1", visitorID).ToSql()
	if err != nil {
		return models.Visitor{}, fmt.Errorf("visitor_repo.GetOne: %w: %v", storage.ErrDBBuildingQuery, err)
	}

	visitor := visitor{}
	err = visitorRepo.driver.Get(&visitor, query, args...)
	if err == sql.ErrNoRows {
		return models.Visitor{}, fmt.Errorf("visitor_repo.GetOne: %w", storage.NewNotFound("visitor"))
	} else if err != nil {
		return models.Visitor{}, fmt.Errorf("visitor_repo.GetOne: %w: %v", storage.ErrDBQuery, err)
	}

	return visitor.toModels(), nil
}

func visitorSearchAsSQL(query string) squirrel.Sqlizer {
	likeQuery := "%" + strings.ToLower(query) + "%"
	return squirrel.Or{
		squirrel.Expr("visitor.resident_id ILIKE ?", likeQuery),
		squirrel.Expr("visitor.first_name ILIKE ?", likeQuery),
		squirrel.Expr("visitor.last_name ILIKE ?", likeQuery),
	}
}

// visitorStatusAsSQL: AnyStatus means "no filter" (nil, nil); any other unmapped status is an error, not a silent no-op
func visitorStatusAsSQL(status models.Status) (squirrel.Sqlizer, error) {
	if status == models.AnyStatus {
		return nil, nil
	}
	if status == models.ActiveStatus {
		return squirrel.And{
			squirrel.Expr("visitor.access_start <= extract(epoch from now())"),
			squirrel.Expr("visitor.access_end >= extract(epoch from now())"),
		}, nil
	}
	return nil, fmt.Errorf("visitor_repo.visitorStatusAsSQL: status %v: %w", status, storage.ErrUnsupportedStatus)
}

func visitorFilterToEq(f models.VisitorFilter) squirrel.Eq {
	eq := squirrel.Eq{}
	if f.ID != nil {
		eq["id"] = *f.ID
	}
	if f.ResidentID != nil {
		eq["resident_id"] = *f.ResidentID
	}
	if f.FirstName != nil {
		eq["first_name"] = *f.FirstName
	}
	if f.LastName != nil {
		eq["last_name"] = *f.LastName
	}
	return eq
}
