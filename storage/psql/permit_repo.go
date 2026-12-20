package psql

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/Masterminds/squirrel"
	"github.com/dannyvelas/parkspot-backend/config"
	"github.com/dannyvelas/parkspot-backend/models"
	"github.com/dannyvelas/parkspot-backend/storage"
	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"
)

type PermitRepo struct {
	driver        *sqlx.DB
	permitColumns []string
}

func NewPermitRepo(driver *sqlx.DB) storage.PermitRepo {
	permitColumns := []string{
		"permit.id",
		"permit.resident_id",
		"permit.car_id",
		"permit.license_plate",
		"permit.color",
		"permit.make",
		"permit.model",
		"permit.start_ts",
		"permit.end_ts",
		"permit.request_ts",
		"permit.affects_days",
		"permit.exception_reason",
	}

	return PermitRepo{
		driver:        driver,
		permitColumns: permitColumns,
	}
}

func (permitRepo PermitRepo) SelectWhere(permitFilter models.PermitFilter, page storage.Page) ([]models.Permit, error) {
	permitSelect := stmtBuilder.Select(permitRepo.permitColumns...).From("permit")
	selector, err := applyPermitFilter(permitSelect, permitFilter)
	if err != nil {
		return nil, fmt.Errorf("permit_repo.SelectWhere: %w", err)
	}
	selector = applyPage(selector, page, orderByID(page.Reversed))

	query, args, err := selector.ToSql()
	if err != nil {
		return nil, fmt.Errorf("permit_repo.SelectWhere: %w: %v", storage.ErrDBBuildingQuery, err)
	}

	permits := permitSlice{}
	if err := permitRepo.driver.Select(&permits, query, args...); err != nil {
		return nil, fmt.Errorf("permit_repo.SelectWhere: %w: %v. %s. %v", storage.ErrDBQuery, err, query, args)
	}

	return permits.toModels(), nil
}

func (permitRepo PermitRepo) SelectCountWhere(permitFilter models.PermitFilter) (int, error) {
	selector, err := applyPermitFilter(stmtBuilder.Select("count(*)").From("permit"), permitFilter)
	if err != nil {
		return 0, fmt.Errorf("permit_repo.SelectCountWhere: %w", err)
	}

	query, args, err := selector.ToSql()
	if err != nil {
		return 0, fmt.Errorf("permit_repo.SelectCountWhere: %w: %v", storage.ErrDBBuildingQuery, err)
	}

	var totalAmount int
	if err := permitRepo.driver.Get(&totalAmount, query, args...); err != nil {
		return 0, fmt.Errorf("permit_repo.SelectCountWhere: %w: %v", storage.ErrDBQuery, err)
	}

	return totalAmount, nil
}

func (permitRepo PermitRepo) GetOne(id int) (models.Permit, error) {
	query, args, err := stmtBuilder.Select(permitRepo.permitColumns...).From("permit").Where("permit.id = $1", id).ToSql()
	if err != nil {
		return models.Permit{}, fmt.Errorf("permit_repo.GetOne: %w: %v", storage.ErrDBBuildingQuery, err)
	}

	permit := permit{}
	if err := permitRepo.driver.Get(&permit, query, args...); err == sql.ErrNoRows {
		return models.Permit{}, fmt.Errorf("permit_repo.GetOne: %w", storage.NewNotFound("permit"))
	} else if err != nil {
		return models.Permit{}, fmt.Errorf("permit_repo.GetOne: %w: %v", storage.ErrDBQuery, err)
	}

	return permit.toModels(), nil
}

func (permitRepo PermitRepo) Create(plan storage.PermitCreationPlan) (models.Permit, error) {
	tx, err := permitRepo.driver.Beginx()
	if err != nil {
		return models.Permit{}, fmt.Errorf("permit_repo.Create: %w: %v", storage.ErrDBExec, err)
	}
	defer func() { _ = tx.Rollback() }()

	permit := plan.Permit
	if plan.NewCar != nil {
		newCar, err := insertCar(tx, *plan.NewCar)
		if err != nil {
			return models.Permit{}, fmt.Errorf("permit_repo.Create: %w", err)
		}
		permit.CarID = newCar.ID
	} else {
		permit.CarID = plan.ExistingCarID
	}

	if permit.ExceptionReason == "" {
		var residentRow struct {
			UnlimDays bool `db:"unlim_days"`
		}
		if err := tx.Get(&residentRow, "SELECT unlim_days FROM resident WHERE id = $1 FOR UPDATE", permit.ResidentID); err == sql.ErrNoRows {
			return models.Permit{}, fmt.Errorf("permit_repo.Create: %w", storage.ErrReferenceNotFound)
		} else if err != nil {
			return models.Permit{}, fmt.Errorf("permit_repo.Create: %w: %v", storage.ErrDBExec, err)
		}
		permit.AffectsDays = !residentRow.UnlimDays

		var activeCount int
		if err := tx.Get(
			&activeCount,
			"SELECT count(*) FROM permit WHERE resident_id = $1 AND start_ts <= $2 AND end_ts >= $3",
			permit.ResidentID, permit.EndDate.Unix(), permit.StartDate.Unix(),
		); err != nil {
			return models.Permit{}, fmt.Errorf("permit_repo.Create: %w: %v", storage.ErrDBExec, err)
		}
		if activeCount >= config.MaxActivePermitsPerResident {
			return models.Permit{}, fmt.Errorf("permit_repo.Create: %w", storage.ErrResidentTooManyActivePermits)
		}
	}

	if permit.AffectsDays {
		var newAmtUsed int
		if err := tx.Get(
			&newAmtUsed,
			"UPDATE resident SET amt_parking_days_used = amt_parking_days_used + $1 WHERE id = $2 RETURNING amt_parking_days_used",
			plan.PermitLength, permit.ResidentID,
		); err == sql.ErrNoRows {
			return models.Permit{}, fmt.Errorf("permit_repo.Create: %w", storage.ErrReferenceNotFound)
		} else if err != nil {
			return models.Permit{}, fmt.Errorf("permit_repo.Create: %w: %v", storage.ErrDBExec, err)
		}

		oldAmtUsed := newAmtUsed - plan.PermitLength
		if newAmtUsed > config.MaxParkingDays {
			return models.Permit{}, fmt.Errorf("permit_repo.Create: %w", storage.ResidentDaysExceeded{AmtDaysUsed: oldAmtUsed})
		}

		if _, err := tx.Exec("UPDATE car SET amt_parking_days_used = amt_parking_days_used + $1 WHERE id = $2", plan.PermitLength, permit.CarID); err != nil {
			return models.Permit{}, fmt.Errorf("permit_repo.Create: %w: %v", storage.ErrDBExec, err)
		}
	}

	newPermit, err := permitRepo.insertPermitInTx(tx, permit)
	if err != nil {
		return models.Permit{}, fmt.Errorf("permit_repo.Create: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return models.Permit{}, fmt.Errorf("permit_repo.Create: %w: %v", storage.ErrDBExec, err)
	}

	return newPermit, nil
}

func (permitRepo PermitRepo) Delete(id int) error {
	tx, err := permitRepo.driver.Beginx()
	if err != nil {
		return fmt.Errorf("permit_repo.Delete: %w: %v", storage.ErrDBExec, err)
	}
	defer func() { _ = tx.Rollback() }()

	query, args, err := stmtBuilder.Select(permitRepo.permitColumns...).From("permit").Where("permit.id = $1", id).ToSql()
	if err != nil {
		return fmt.Errorf("permit_repo.Delete: %w: %v", storage.ErrDBBuildingQuery, err)
	}

	row := permit{}
	if err := tx.Get(&row, query, args...); err == sql.ErrNoRows {
		return fmt.Errorf("permit_repo.Delete: %w", storage.NewNotFound("permit"))
	} else if err != nil {
		return fmt.Errorf("permit_repo.Delete: %w: %v", storage.ErrDBQuery, err)
	}

	res, err := tx.Exec("DELETE FROM permit WHERE id = $1", id)
	if err != nil {
		return fmt.Errorf("permit_repo.Delete: %w: %v", storage.ErrDBExec, err)
	}

	if rowsAffected, err := res.RowsAffected(); err != nil {
		return fmt.Errorf("permit_repo.Delete: %w: %v", storage.ErrDBGetRowsAffected, err)
	} else if rowsAffected == 0 {
		return fmt.Errorf("permit_repo.Delete: %w", storage.NewNotFound("permit"))
	}

	permit := row.toModels()
	if permit.AffectsDays {
		permitLength := int(permit.EndDate.Sub(permit.StartDate).Hours() / 24)
		if _, err := tx.Exec("UPDATE resident SET amt_parking_days_used = amt_parking_days_used - $1 WHERE id = $2", permitLength, permit.ResidentID); err != nil {
			return fmt.Errorf("permit_repo.Delete: %w: %v", storage.ErrDBExec, err)
		}
		if _, err := tx.Exec("UPDATE car SET amt_parking_days_used = amt_parking_days_used - $1 WHERE id = $2", permitLength, permit.CarID); err != nil {
			return fmt.Errorf("permit_repo.Delete: %w: %v", storage.ErrDBExec, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("permit_repo.Delete: %w: %v", storage.ErrDBExec, err)
	}

	return nil
}

func (permitRepo PermitRepo) Update(patch models.PermitPatch) (models.Permit, error) {
	setMap := squirrel.Eq{}
	if patch.LicensePlate != nil {
		setMap["license_plate"] = *patch.LicensePlate
	}
	if patch.Color != nil {
		setMap["color"] = *patch.Color
	}
	if patch.Make != nil {
		setMap["make"] = *patch.Make
	}
	if patch.Model != nil {
		setMap["model"] = *patch.Model
	}

	permitUpdate := stmtBuilder.Update("permit").SetMap(setMap)
	query, args, err := permitUpdate.
		Where("permit.id = ?", patch.ID).
		Suffix("RETURNING " + strings.Join(permitRepo.permitColumns, ", ")).
		ToSql()
	if err != nil {
		return models.Permit{}, fmt.Errorf("permit_repo.Update: %w: %v", storage.ErrDBBuildingQuery, err)
	}

	row := permit{}
	if err := permitRepo.driver.Get(&row, query, args...); err == sql.ErrNoRows {
		return models.Permit{}, fmt.Errorf("permit_repo.Update: %w", storage.NewNotFound("permit"))
	} else if err != nil {
		return models.Permit{}, fmt.Errorf("permit_repo.Update: %w: %v", storage.ErrDBExec, err)
	}

	return row.toModels(), nil
}

func (permitRepo PermitRepo) insertPermitInTx(tx *sqlx.Tx, desiredPermit models.Permit) (models.Permit, error) {
	nullableReason := sql.NullString{}
	if desiredPermit.ExceptionReason != "" {
		nullableReason = sql.NullString{String: desiredPermit.ExceptionReason, Valid: true}
	}

	query, args, err := stmtBuilder.
		Insert("permit").
		SetMap(squirrel.Eq{
			"resident_id":      desiredPermit.ResidentID,
			"car_id":           desiredPermit.CarID,
			"license_plate":    desiredPermit.LicensePlate,
			"color":            desiredPermit.Color,
			"make":             desiredPermit.Make,
			"model":            desiredPermit.Model,
			"start_ts":         desiredPermit.StartDate.Unix(),
			"end_ts":           desiredPermit.EndDate.Unix(),
			"request_ts":       time.Now().Unix(),
			"affects_days":     desiredPermit.AffectsDays,
			"exception_reason": nullableReason,
		}).
		Suffix("RETURNING " + strings.Join(permitRepo.permitColumns, ", ")).
		ToSql()
	if err != nil {
		return models.Permit{}, fmt.Errorf("insertPermitInTx: %w: %v", storage.ErrDBBuildingQuery, err)
	}

	row := permit{}
	if err := tx.Get(&row, query, args...); err != nil {
		var pqErr *pq.Error
		if errors.As(err, &pqErr) && pqErr.Code.Name() == "exclusion_violation" {
			return models.Permit{}, fmt.Errorf("insertPermitInTx: %w", storage.NewCarActivePermit(pqErr.Constraint))
		}
		if translated, ok := asConstraintViolation(err); ok {
			return models.Permit{}, fmt.Errorf("insertPermitInTx: %w", translated)
		}
		return models.Permit{}, fmt.Errorf("insertPermitInTx: %w: %v", storage.ErrDBExec, err)
	}

	return row.toModels(), nil
}

func applyPermitFilter(selector squirrel.SelectBuilder, f models.PermitFilter) (squirrel.SelectBuilder, error) {
	selector = selector.Where(permitFilterToEq(f))

	if f.Search != "" {
		selector = selector.Where(permitSearchAsSQL(f.Search))
	}

	statusSQL, err := permitStatusAsSQL(f.Status)
	if err != nil {
		return selector, err
	}
	if statusSQL != nil {
		selector = selector.Where(statusSQL)
	}

	if f.ActiveDuring != nil {
		selector = selector.
			Where("permit.start_ts <= ?", f.ActiveDuring.End.Unix()).
			Where("permit.end_ts >= ?", f.ActiveDuring.Start.Unix())
	}

	return selector, nil
}

func permitSearchAsSQL(query string) squirrel.Sqlizer {
	lcQuery := strings.ToLower(query)
	return squirrel.Or{
		squirrel.Expr("LOWER(CAST(permit.id AS TEXT)) = ?", lcQuery),
		squirrel.Expr("LOWER(permit.resident_id) = ?", lcQuery),
		squirrel.Expr("LOWER(permit.license_plate) = ?", lcQuery),
		squirrel.Expr("LOWER(permit.color) = ?", lcQuery),
		squirrel.Expr("LOWER(permit.make) = ?", lcQuery),
		squirrel.Expr("LOWER(permit.model) = ?", lcQuery),
	}
}

func permitStatusAsSQL(status models.Status) (squirrel.Sqlizer, error) {
	if status == models.AnyStatus {
		return nil, nil
	}

	statusToSQL := map[models.Status]squirrel.Sqlizer{
		models.ActiveStatus: squirrel.And{
			squirrel.Expr("permit.start_ts <= extract(epoch from now())"),
			squirrel.Expr("permit.end_ts >= extract(epoch from now())"),
		},
		models.ExceptionStatus: squirrel.Expr("permit.exception_reason IS NOT NULL"),
		models.ExpiredStatus:   squirrel.Expr("permit.end_ts <= extract(epoch from (CURRENT_DATE-2))"),
	}

	whereSQL, ok := statusToSQL[status]
	if !ok {
		return nil, fmt.Errorf("permit_repo.permitStatusAsSQL: status %v: %w", status, storage.ErrUnsupportedStatus)
	}
	return whereSQL, nil
}

func permitFilterToEq(f models.PermitFilter) squirrel.Eq {
	eq := squirrel.Eq{}
	if f.ResidentID != nil {
		eq["resident_id"] = *f.ResidentID
	}
	if f.CarID != nil {
		eq["car_id"] = *f.CarID
	}
	if f.LicensePlate != nil {
		eq["license_plate"] = *f.LicensePlate
	}
	if f.Color != nil {
		eq["color"] = *f.Color
	}
	if f.Make != nil {
		eq["make"] = *f.Make
	}
	if f.Model != nil {
		eq["model"] = *f.Model
	}
	return eq
}
