package storage

import (
	"github.com/dannyvelas/parkspot-backend/models"
	"github.com/dannyvelas/parkspot-backend/storage/selectopts"
)

type CarRepo interface {
	GetOne(id string) (models.Car, error)
	GetOneByLicensePlate(licensePlate string) (models.Car, error)
	SelectWhere(carFilter models.CarFilter, selectOpts ...selectopts.SelectOpt) ([]models.Car, error)
	SelectCountWhere(carFilter models.CarFilter, selectOpts ...selectopts.SelectOpt) (int, error)
	Create(desiredCar models.Car) (string, error)
	AddToAmtParkingDaysUsed(id string, days int) error
	Update(patch models.CarPatch) error
	Delete(id string) error
}
