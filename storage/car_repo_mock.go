package storage

import (
	"github.com/dannyvelas/parkspot-backend/models"
	"github.com/dannyvelas/parkspot-backend/util"
	"github.com/google/uuid"
)

type CarRepoMock struct {
	cars []models.Car
}

func NewCarRepoMock() CarRepoMock {
	return CarRepoMock{cars: make([]models.Car, 0)}
}

func (carRepoMock *CarRepoMock) GetOne(id string) (models.Car, error) {
	i := util.Find(carRepoMock.cars, func(car models.Car) bool { return car.ID == id })
	if i < 0 {
		return models.Car{}, NewNotFound("car")
	}
	return carRepoMock.cars[i], nil
}

func (carRepoMock *CarRepoMock) GetOneByLicensePlate(licensePlate string) (models.Car, error) {
	i := util.Find(carRepoMock.cars, func(car models.Car) bool { return car.LicensePlate == licensePlate })
	if i < 0 {
		return models.Car{}, NewNotFound("car")
	}
	return carRepoMock.cars[i], nil
}

func (carRepoMock *CarRepoMock) SelectWhere(carFilter models.CarFilter) ([]models.Car, error) {
	var carsFound []models.Car
	for _, car := range carRepoMock.cars {
		if (carFilter.ResidentID == nil || *carFilter.ResidentID == car.ResidentID) &&
			(carFilter.LicensePlate == nil || *carFilter.LicensePlate == car.LicensePlate) &&
			(carFilter.Color == nil || *carFilter.Color == car.Color) &&
			(carFilter.Make == nil || *carFilter.Make == car.Make) &&
			(carFilter.Model == nil || *carFilter.Model == car.Model) {
			carsFound = append(carsFound, car)
		}
	}
	return carsFound, nil
}

func (carRepoMock *CarRepoMock) SelectCountWhere(carFilter models.CarFilter) (int, error) {
	return len(carRepoMock.cars), nil
}

func (carRepoMock *CarRepoMock) Create(car models.Car) (string, error) {
	if car.ID == "" {
		car.ID = uuid.NewString()
	}
	carRepoMock.cars = append(carRepoMock.cars, car)

	return car.ID, nil
}

func (carRepoMock *CarRepoMock) AddToAmtParkingDaysUsed(id string, days int) error {
	i := util.Find(carRepoMock.cars, func(car models.Car) bool { return car.ID == id })
	if i == -1 {
		return NewNotFound("car")
	}
	car := &carRepoMock.cars[i]

	*car.AmtParkingDaysUsed = *car.AmtParkingDaysUsed + days
	return nil
}

func (carRepoMock *CarRepoMock) Update(patch models.CarPatch) error {
	i := util.Find(carRepoMock.cars, func(car models.Car) bool { return car.ID == patch.ID })
	if i < 0 {
		return NewNotFound("car")
	}
	car := &carRepoMock.cars[i]
	if patch.LicensePlate != nil {
		car.LicensePlate = *patch.LicensePlate
	}
	if patch.Color != nil {
		car.Color = *patch.Color
	}
	if patch.Make != nil {
		car.Make = *patch.Make
	}
	if patch.Model != nil {
		car.Model = *patch.Model
	}
	if patch.AmtParkingDaysUsed != nil {
		*car.AmtParkingDaysUsed = *patch.AmtParkingDaysUsed
	}
	return nil
}

func (carRepoMock *CarRepoMock) Delete(id string) error {
	i := util.Find(carRepoMock.cars, func(car models.Car) bool { return car.ID == id })
	if i == -1 {
		return NewNotFound("car")
	}
	cars := carRepoMock.cars

	// replace the element at the index you want to delete with the last element
	cars[i] = cars[len(cars)-1]

	// re-size slice to remove the last element
	carRepoMock.cars = cars[:len(cars)-1]

	return nil
}
