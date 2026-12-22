package storage

import (
	"github.com/dannyvelas/parkspot-backend/models"
)

type CarRepo interface {
	GetOne(id string) (models.Car, error)
	GetOneByLicensePlate(residentID, licensePlate string) (models.Car, error)
	SelectWhere(carFilter models.CarFilter, page Page) ([]models.Car, error)
	SelectCountWhere(carFilter models.CarFilter) (int, error)
	Create(desiredCar models.Car) (models.Car, error)
	AddToAmtParkingDaysUsed(id string, days int) error
	Update(patch models.CarPatch) (models.Car, error)
	Delete(id string) error
}
