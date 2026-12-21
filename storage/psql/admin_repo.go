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

type AdminRepo struct {
	driver       *sqlx.DB
	adminColumns []string
}

func NewAdminRepo(driver *sqlx.DB) storage.AdminRepo {
	adminColumns := []string{
		"id",
		"first_name",
		"last_name",
		"email",
		"password",
		"is_privileged",
		"token_version",
	}
	return AdminRepo{driver, adminColumns}
}

func (adminRepo AdminRepo) GetOne(id string) (models.Admin, error) {
	if id == "" {
		return models.Admin{}, fmt.Errorf("admin_repo.GetOne: %w: Empty ID", storage.ErrDBInvalidArg)
	}

	query, args, err := stmtBuilder.Select(adminRepo.adminColumns...).From("admin").Where("LOWER(id) = LOWER(?)", id).ToSql()
	if err != nil {
		return models.Admin{}, fmt.Errorf("admin_repo.GetOne: %w: %v", storage.ErrDBBuildingQuery, err)
	}

	var admin admin
	if err := adminRepo.driver.Get(&admin, query, args...); err == sql.ErrNoRows {
		return models.Admin{}, fmt.Errorf("admin_repo.GetOne: %w", storage.NewNotFound("admin"))
	} else if err != nil {
		return models.Admin{}, fmt.Errorf("admin_repo.GetOne: %w: %v", storage.ErrDBQueryScanOneRow, err)
	}

	return admin.toModels(), nil
}

func (adminRepo AdminRepo) Update(patch models.AdminPatch) (models.Admin, error) {
	setMap := squirrel.Eq{}
	if patch.FirstName != nil {
		setMap["first_name"] = *patch.FirstName
	}
	if patch.LastName != nil {
		setMap["last_name"] = *patch.LastName
	}
	if patch.Email != nil {
		setMap["email"] = *patch.Email
	}
	if patch.Password != nil {
		setMap["password"] = *patch.Password
	}
	if patch.IsPrivileged != nil {
		setMap["is_privileged"] = *patch.IsPrivileged
	}

	query, args, err := stmtBuilder.
		Update("admin").
		SetMap(setMap).
		Where("admin.id = ?", patch.ID).
		Suffix("RETURNING " + strings.Join(adminRepo.adminColumns, ", ")).
		ToSql()
	if err != nil {
		return models.Admin{}, fmt.Errorf("admin_repo.Update: %w: %v", storage.ErrDBBuildingQuery, err)
	}

	row := admin{}
	if err := adminRepo.driver.Get(&row, query, args...); err == sql.ErrNoRows {
		return models.Admin{}, fmt.Errorf("admin_repo.Update: %w", storage.NewNotFound("admin"))
	} else if err != nil {
		if translated, ok := asConstraintViolation(err); ok {
			return models.Admin{}, fmt.Errorf("admin_repo.Update: %w", translated)
		}
		return models.Admin{}, fmt.Errorf("admin_repo.Update: %w: %v", storage.ErrDBExec, err)
	}

	return row.toModels(), nil
}

func (adminRepo AdminRepo) IncrementTokenVersion(id string) error {
	const query = `UPDATE admin SET token_version = token_version + 1 WHERE id = $1`

	if _, err := adminRepo.driver.Exec(query, id); err != nil {
		return fmt.Errorf("admin_repo.IncrementTokenVersion: %w: %v", storage.ErrDBExec, err)
	}

	return nil
}

func (adminRepo AdminRepo) Create(desiredAdmin models.Admin) (models.Admin, error) {
	query, args, err := stmtBuilder.
		Insert("admin").
		SetMap(squirrel.Eq{
			"id":            desiredAdmin.ID,
			"first_name":    desiredAdmin.FirstName,
			"last_name":     desiredAdmin.LastName,
			"email":         desiredAdmin.Email,
			"password":      desiredAdmin.Password,
			"is_privileged": desiredAdmin.IsPrivileged,
		}).
		Suffix("RETURNING " + strings.Join(adminRepo.adminColumns, ", ")).
		ToSql()
	if err != nil {
		return models.Admin{}, fmt.Errorf("admin_repo.Create: %w: %v", storage.ErrDBBuildingQuery, err)
	}

	row := admin{}
	if err := adminRepo.driver.Get(&row, query, args...); err != nil {
		if translated, ok := asConstraintViolation(err); ok {
			return models.Admin{}, fmt.Errorf("admin_repo.Create: %w", translated)
		}
		return models.Admin{}, fmt.Errorf("admin_repo.Create: %w: %v", storage.ErrDBExec, err)
	}

	return row.toModels(), nil
}

func (adminRepo AdminRepo) Delete(id string) error {
	const query = `DELETE FROM admin WHERE id = $1`

	res, err := adminRepo.driver.Exec(query, id)
	if err != nil {
		return fmt.Errorf("admin_repo.Delete: %w: %v", storage.ErrDBExec, err)
	}

	if rowsAffected, err := res.RowsAffected(); err != nil {
		return fmt.Errorf("admin_repo.Delete: %w: %v", storage.ErrDBGetRowsAffected, err)
	} else if rowsAffected == 0 {
		return fmt.Errorf("admin_repo.Delete: %w", storage.NewNotFound("admin"))
	}

	return nil
}
