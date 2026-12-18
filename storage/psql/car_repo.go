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

type CarRepo struct {
	driver      *sqlx.DB
	carSelect   squirrel.SelectBuilder
	countSelect squirrel.SelectBuilder
}

var carColumns = []string{
	"car.id",
	"car.resident_id",
	"car.license_plate",
	"car.color",
	"car.make",
	"car.model",
	"car.amt_parking_days_used",
}

func NewCarRepo(driver *sqlx.DB) storage.CarRepo {
	carSelect := stmtBuilder.Select(carColumns...).From("car")
	countSelect := stmtBuilder.Select("count(*)").From("car")

	return CarRepo{
		driver:      driver,
		carSelect:   carSelect,
		countSelect: countSelect,
	}
}

func (carRepo CarRepo) GetOne(id string) (models.Car, error) {
	query, args, err := carRepo.carSelect.Where("car.id = $1", id).ToSql()
	if err != nil {
		return models.Car{}, fmt.Errorf("car_repo.GetOne: %w: %v", storage.ErrDBBuildingQuery, err)
	}

	car := car{}
	if err := carRepo.driver.Get(&car, query, args...); err == sql.ErrNoRows {
		return models.Car{}, fmt.Errorf("car_repo.GetOne: %w", storage.NewNotFound("car"))
	} else if err != nil {
		return models.Car{}, fmt.Errorf("car_repo.GetOne: %w: %v", storage.ErrDBQuery, err)
	}

	return car.toModels(), nil
}

func (carRepo CarRepo) GetOneByLicensePlate(licensePlate string) (models.Car, error) {
	query, args, err := carRepo.carSelect.Where("car.license_plate = $1", licensePlate).ToSql()
	if err != nil {
		return models.Car{}, fmt.Errorf("car_repo.GetOneByLicensePlate: %w: %v", storage.ErrDBBuildingQuery, err)
	}

	car := car{}
	if err := carRepo.driver.Get(&car, query, args...); err == sql.ErrNoRows {
		return models.Car{}, fmt.Errorf("car_repo.GetOneByLicensePlate: %w", storage.NewNotFound("car"))
	} else if err != nil {
		return models.Car{}, fmt.Errorf("car_repo.GetOneByLicensePlate: %w: %v", storage.ErrDBQuery, err)
	}

	return car.toModels(), nil
}

func (carRepo CarRepo) SelectWhere(carFilter models.CarFilter, page storage.Page) ([]models.Car, error) {
	selector := applyPage(applyCarFilter(carRepo.carSelect, carFilter), page, orderByID(page.Reversed))

	query, args, err := selector.ToSql()
	if err != nil {
		return nil, fmt.Errorf("car_repo.SelectWhere: %w: %v", storage.ErrDBBuildingQuery, err)
	}

	cars := carSlice{}
	if err := carRepo.driver.Select(&cars, query, args...); err != nil {
		return nil, fmt.Errorf("car_repo.SelectWhere: %w: %v", storage.ErrDBQuery, err)
	}

	return cars.toModels(), nil
}

func (carRepo CarRepo) SelectCountWhere(carFilter models.CarFilter) (int, error) {
	selector := applyCarFilter(carRepo.countSelect, carFilter)

	query, args, err := selector.ToSql()
	if err != nil {
		return 0, fmt.Errorf("car_repo.SelectCountWhere: %w: %v", storage.ErrDBBuildingQuery, err)
	}

	var totalAmount int
	if err := carRepo.driver.Get(&totalAmount, query, args...); err != nil {
		return 0, fmt.Errorf("car_repo.SelectCountWhere: %w: %v", storage.ErrDBQuery, err)
	}

	return totalAmount, nil
}

func (carRepo CarRepo) Create(desiredCar models.Car) (string, error) {
	return insertCar(carRepo.driver, desiredCar)
}

func (carRepo CarRepo) AddToAmtParkingDaysUsed(id string, days int) error {
	const query = `
    UPDATE car SET amt_parking_days_used = amt_parking_days_used + $1
    WHERE id = $2
  `

	if _, err := carRepo.driver.Exec(query, days, id); err != nil {
		return fmt.Errorf("car_repo.AddToAmtParkingDaysUsed: %w: %v", storage.ErrDBExec, err)
	}

	return nil
}

func (carRepo CarRepo) Update(patch models.CarPatch) (models.Car, error) {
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
	if patch.AmtParkingDaysUsed != nil {
		setMap["amt_parking_days_used"] = *patch.AmtParkingDaysUsed
	}

	carUpdate := stmtBuilder.Update("car").SetMap(setMap)
	query, args, err := carUpdate.
		Where("car.id = ?", patch.ID).
		Suffix("RETURNING " + strings.Join(carColumns, ", ")).
		ToSql()
	if err != nil {
		return models.Car{}, fmt.Errorf("car_repo.Update: %w: %v", storage.ErrDBBuildingQuery, err)
	}

	row := car{}
	if err := carRepo.driver.Get(&row, query, args...); err == sql.ErrNoRows {
		return models.Car{}, fmt.Errorf("car_repo.Update: %w", storage.NewNotFound("car"))
	} else if err != nil {
		if translated, ok := asConstraintViolation(err); ok {
			return models.Car{}, fmt.Errorf("car_repo.Update: %w", translated)
		}
		return models.Car{}, fmt.Errorf("car_repo.Update: %w: %v", storage.ErrDBExec, err)
	}

	return row.toModels(), nil
}

func (carRepo CarRepo) Delete(id string) error {
	const query = `DELETE FROM car WHERE id = $1`

	if _, err := carRepo.driver.Exec(query, id); err != nil {
		return fmt.Errorf("car_repo.Delete: %w: %v", storage.ErrDBExec, err)
	}

	return nil
}

func insertCar(g sqlGetter, desiredCar models.Car) (string, error) {
	updateMap := make(squirrel.Eq)
	if desiredCar.ID != "" {
		updateMap["id"] = desiredCar.ID
	}
	updateMap["resident_id"] = desiredCar.ResidentID
	updateMap["license_plate"] = desiredCar.LicensePlate
	updateMap["color"] = desiredCar.Color
	updateMap["make"] = desiredCar.Make
	updateMap["model"] = desiredCar.Model

	query, args, err := stmtBuilder.Insert("car").SetMap(updateMap).Suffix("RETURNING id").ToSql()
	if err != nil {
		return "", fmt.Errorf("insertCar: %w: %v", storage.ErrDBBuildingQuery, err)
	}

	var id string
	if err := g.Get(&id, query, args...); err != nil {
		if translated, ok := asConstraintViolation(err); ok {
			return "", fmt.Errorf("insertCar: %w", translated)
		}
		return "", fmt.Errorf("insertCar: %w: %v", storage.ErrDBExec, err)
	}

	return id, nil
}

func applyCarFilter(selector squirrel.SelectBuilder, f models.CarFilter) squirrel.SelectBuilder {
	selector = selector.Where(carFilterToEq(f))

	if f.Search != "" {
		selector = selector.Where(carSearchAsSQL(f.Search))
	}
	return selector
}

func carSearchAsSQL(query string) squirrel.Sqlizer {
	lcQuery := strings.ToLower(query)
	return squirrel.Or{
		squirrel.Expr("LOWER(car.resident_id) = ?", lcQuery),
		squirrel.Expr("LOWER(car.license_plate) = ?", lcQuery),
		squirrel.Expr("LOWER(car.color) = ?", lcQuery),
		squirrel.Expr("LOWER(car.make) = ?", lcQuery),
		squirrel.Expr("LOWER(car.model) = ?", lcQuery),
	}
}

func carFilterToEq(f models.CarFilter) squirrel.Eq {
	eq := squirrel.Eq{}
	if f.ResidentID != nil {
		eq["resident_id"] = *f.ResidentID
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
