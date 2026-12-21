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

type ResidentRepo struct {
	driver          *sqlx.DB
	residentColumns []string
}

func NewResidentRepo(driver *sqlx.DB) storage.ResidentRepo {
	residentColumns := []string{
		"id",
		"first_name",
		"last_name",
		"phone",
		"email",
		"password",
		"unlim_days",
		"amt_parking_days_used",
		"token_version",
	}

	return ResidentRepo{
		driver:          driver,
		residentColumns: residentColumns,
	}
}

func (residentRepo ResidentRepo) GetOne(id string) (models.Resident, error) {
	query, args, err := stmtBuilder.Select(residentRepo.residentColumns...).From("resident").Where("id = $1", id).ToSql()
	if err != nil {
		return models.Resident{}, fmt.Errorf("resident_repo.GetOne: %w: %v", storage.ErrDBBuildingQuery, err)
	}

	resident := resident{}
	err = residentRepo.driver.Get(&resident, query, args...)
	if err == sql.ErrNoRows {
		return models.Resident{}, fmt.Errorf("resident_repo.GetOne: %w", storage.NewNotFound("resident"))
	} else if err != nil {
		return models.Resident{}, fmt.Errorf("resident_repo.GetOne: %w: %v", storage.ErrDBQuery, err)
	}

	return resident.toModels(), nil
}

func (residentRepo ResidentRepo) SelectWhere(residentFilter models.ResidentFilter, page storage.Page) ([]models.Resident, error) {
	residentSelect := stmtBuilder.Select(residentRepo.residentColumns...).From("resident")
	selector := applyPage(applyResidentFilter(residentSelect, residentFilter), page, "first_name ASC")

	query, args, err := selector.ToSql()
	if err != nil {
		return nil, fmt.Errorf("resident_repo.SelectWhere: %w: %v", storage.ErrDBBuildingQuery, err)
	}

	residents := residentSlice{}
	if err := residentRepo.driver.Select(&residents, query, args...); err != nil {
		return nil, fmt.Errorf("resident_repo.SelectWhere: %w: %v", storage.ErrDBQuery, err)
	}

	return residents.toModels(), nil
}

func (residentRepo ResidentRepo) SelectCountWhere(residentFilter models.ResidentFilter) (int, error) {
	selector := applyResidentFilter(stmtBuilder.Select("count(*)").From("resident"), residentFilter)

	query, args, err := selector.ToSql()
	if err != nil {
		return 0, fmt.Errorf("resident_repo.SelectCountWhere: %w: %v", storage.ErrDBBuildingQuery, err)
	}

	var totalAmount int
	if err := residentRepo.driver.Get(&totalAmount, query, args...); err != nil {
		return 0, fmt.Errorf("resident_repo.SelectCountWhere: %w: %v", storage.ErrDBQuery, err)
	}

	return totalAmount, nil
}

func (residentRepo ResidentRepo) AddToAmtParkingDaysUsed(id string, days int) error {
	const query = `
    UPDATE resident SET amt_parking_days_used = amt_parking_days_used + $1
    WHERE id = $2
  `

	if _, err := residentRepo.driver.Exec(query, days, id); err != nil {
		return fmt.Errorf("resident_repo.AddToAmtParkingDaysUsed: %w: %v", storage.ErrDBExec, err)
	}

	return nil
}

func (residentRepo ResidentRepo) IncrementTokenVersion(id string) error {
	const query = `UPDATE resident SET token_version = token_version + 1 WHERE id = $1`

	_, err := residentRepo.driver.Exec(query, id)
	if err != nil {
		return fmt.Errorf("resident_repo.IncrementTokenVersion: %w: %v", storage.ErrDBExec, err)
	}

	return nil
}

func (residentRepo ResidentRepo) Create(desiredResident models.Resident) (models.Resident, error) {
	// cast *resident.UnlimDays to bool
	unlimDays := false
	if desiredResident.UnlimDays != nil {
		unlimDays = *desiredResident.UnlimDays
	}

	query, args, err := stmtBuilder.
		Insert("resident").
		SetMap(squirrel.Eq{
			"id":         desiredResident.ID,
			"first_name": desiredResident.FirstName,
			"last_name":  desiredResident.LastName,
			"phone":      desiredResident.Phone,
			"email":      desiredResident.Email,
			"password":   desiredResident.Password,
			"unlim_days": unlimDays,
		}).
		Suffix("RETURNING " + strings.Join(residentRepo.residentColumns, ", ")).
		ToSql()
	if err != nil {
		return models.Resident{}, fmt.Errorf("resident_repo.Create: %w: %v", storage.ErrDBBuildingQuery, err)
	}

	row := resident{}
	if err := residentRepo.driver.Get(&row, query, args...); err != nil {
		if translated, ok := asConstraintViolation(err); ok {
			return models.Resident{}, fmt.Errorf("resident_repo.Create: %w", translated)
		}
		return models.Resident{}, fmt.Errorf("resident_repo.Create: %w: %v", storage.ErrDBExec, err)
	}

	return row.toModels(), nil
}

func (residentRepo ResidentRepo) Delete(residentID string) error {
	const query = `DELETE FROM resident WHERE id = $1`

	res, err := residentRepo.driver.Exec(query, residentID)
	if err != nil {
		return fmt.Errorf("resident_repo.Delete: %w: %v", storage.ErrDBExec, err)
	}

	if rowsAffected, err := res.RowsAffected(); err != nil {
		return fmt.Errorf("resident_repo.Delete: %w: %v", storage.ErrDBGetRowsAffected, err)
	} else if rowsAffected == 0 {
		return fmt.Errorf("resident_repo.Delete: %w", storage.NewNotFound("resident"))
	}

	return nil
}

func (residentRepo ResidentRepo) Update(patch models.ResidentPatch) (models.Resident, error) {
	setMap := squirrel.Eq{}
	if patch.FirstName != nil {
		setMap["first_name"] = *patch.FirstName
	}
	if patch.LastName != nil {
		setMap["last_name"] = *patch.LastName
	}
	if patch.Phone != nil {
		setMap["phone"] = *patch.Phone
	}
	if patch.Email != nil {
		setMap["email"] = *patch.Email
	}
	if patch.Password != nil {
		setMap["password"] = *patch.Password
	}
	if patch.UnlimDays != nil {
		setMap["unlim_days"] = *patch.UnlimDays
	}
	if patch.AmtParkingDaysUsed != nil {
		setMap["amt_parking_days_used"] = *patch.AmtParkingDaysUsed
	}

	residentUpdate := stmtBuilder.Update("resident").SetMap(setMap)
	query, args, err := residentUpdate.
		Where("resident.id = ?", patch.ID).
		Suffix("RETURNING " + strings.Join(residentRepo.residentColumns, ", ")).
		ToSql()
	if err != nil {
		return models.Resident{}, fmt.Errorf("resident_repo.Update: %w: %v", storage.ErrDBBuildingQuery, err)
	}

	row := resident{}
	if err := residentRepo.driver.Get(&row, query, args...); err == sql.ErrNoRows {
		return models.Resident{}, fmt.Errorf("resident_repo.Update: %w", storage.NewNotFound("resident"))
	} else if err != nil {
		if translated, ok := asConstraintViolation(err); ok {
			return models.Resident{}, fmt.Errorf("resident_repo.Update: %w", translated)
		}
		return models.Resident{}, fmt.Errorf("resident_repo.Update: %w: %v", storage.ErrDBExec, err)
	}

	return row.toModels(), nil
}

func applyResidentFilter(selector squirrel.SelectBuilder, f models.ResidentFilter) squirrel.SelectBuilder {
	eq := squirrel.Eq{}
	if f.ID != nil {
		eq["id"] = *f.ID
	}
	if f.FirstName != nil {
		eq["first_name"] = *f.FirstName
	}
	if f.LastName != nil {
		eq["last_name"] = *f.LastName
	}
	if f.Phone != nil {
		eq["phone"] = *f.Phone
	}
	if f.Email != nil {
		eq["email"] = *f.Email
	}
	selector = selector.Where(eq)

	if f.Search != "" {
		selector = selector.Where(residentSearchAsSQL(f.Search))
	}
	return selector
}

func residentSearchAsSQL(query string) squirrel.Sqlizer {
	lcQuery := strings.ToLower(query)
	return squirrel.Or{
		squirrel.Expr("LOWER(resident.id) = ?", strings.ToLower(lcQuery)),
		squirrel.Expr("LOWER(resident.first_name) = ?", lcQuery),
		squirrel.Expr("LOWER(resident.last_name) = ?", lcQuery),
	}
}
