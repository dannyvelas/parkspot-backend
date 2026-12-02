package app

import (
	"errors"
	"fmt"

	"github.com/dannyvelas/parkspot-backend/models"
	"github.com/dannyvelas/parkspot-backend/models/validator"
	"github.com/dannyvelas/parkspot-backend/storage"
	"github.com/dannyvelas/parkspot-backend/storage/selectopts"
)

type CarService struct {
	carRepo      storage.CarRepo
	residentRepo storage.ResidentRepo
}

func NewCarService(carRepo storage.CarRepo, residentRepo storage.ResidentRepo) CarService {
	return CarService{
		carRepo:      carRepo,
		residentRepo: residentRepo,
	}
}

func (s CarService) GetAll(limit, page int, reversed bool, search, residentID string) (models.ListWithMetadata[models.Car], error) {
	boundedLimit, offset := getBoundedLimitAndOffset(limit, page)

	allCars, err := s.carRepo.SelectWhere(
		models.Car{ResidentID: residentID},
		selectopts.WithLimitAndOffset(boundedLimit, offset),
		selectopts.WithReversed(reversed),
		selectopts.WithSearch(search),
	)
	if err != nil {
		return models.ListWithMetadata[models.Car]{}, fmt.Errorf("error getting cars from car repo: %w", err)
	}

	totalAmount, err := s.carRepo.SelectCountWhere(
		models.Car{ResidentID: residentID},
		selectopts.WithSearch(search),
	)
	if err != nil {
		return models.ListWithMetadata[models.Car]{}, fmt.Errorf("error getting total amount from car repo: %w", err)
	}

	return models.NewListWithMetadata(allCars, totalAmount), nil
}

func (s CarService) GetOne(id string) (models.Car, error) {
	car, err := s.carRepo.GetOne(id)
	if errors.Is(err, storage.NotFound) {
		return models.Car{}, NotFound{Resource: "car"}
	} else if err != nil {
		return models.Car{}, err
	}

	return car, nil
}

func (s CarService) GetOneByLicensePlate(licensePlate string) (models.Car, error) {
	car, err := s.carRepo.GetOneByLicensePlate(licensePlate)
	if errors.Is(err, storage.NotFound) {
		return models.Car{}, NotFound{Resource: "car"}
	} else if err != nil {
		return models.Car{}, err
	}

	return car, nil
}

func (s CarService) Delete(id string) error {
	return s.carRepo.Delete(id)
}

func (s CarService) Update(updatedFields models.Car) (models.Car, error) {
	if updatedFields.LicensePlate == "" && updatedFields.Color == "" && updatedFields.Make == "" && updatedFields.Model == "" && updatedFields.AmtParkingDaysUsed == nil {
		return models.Car{}, AllEditFieldsEmpty{Fields: "licensePlate, color, make, model, amtParkingDaysUsed"}
	}
	if err := validator.EditCar.Run(updatedFields); err != nil {
		return models.Car{}, err
	}

	// if license plate is being updated to a new one, make sure it's unique
	if updatedFields.LicensePlate != "" {
		if cars, err := s.carRepo.SelectWhere(models.Car{LicensePlate: updatedFields.LicensePlate}); err != nil {
			return models.Car{}, fmt.Errorf("car_service.update error getting car by license plate: %w", err)
		} else if len(cars) != 0 && cars[0].ID != updatedFields.ID {
			// it's possible that the car we found with the same licensePlate in the database is the car we're currently updating
			// in this case, don't raise an error
			return models.Car{}, AlreadyExists{Resource: "a car with this licensePlate " + updatedFields.LicensePlate}
		}
	}

	err := s.carRepo.Update(updatedFields)
	if errors.Is(err, storage.NotFound) {
		return models.Car{}, NotFound{Resource: "car"}
	} else if err != nil {
		return models.Car{}, fmt.Errorf("error updating car from carRepo: %w", err)
	}

	car, err := s.GetOne(updatedFields.ID)
	if err != nil {
		return models.Car{}, err
	}

	return car, nil
}

func (s CarService) Create(desiredCar models.Car) (models.Car, error) {
	if err := validator.CreateCar.Run(desiredCar); err != nil {
		return models.Car{}, err
	}
	if residents, err := s.residentRepo.SelectWhere(models.Resident{ID: desiredCar.ResidentID}); err != nil {
		return models.Car{}, fmt.Errorf("carService.Create: error getting resident by id: %w", err)
	} else if len(residents) == 0 {
		return models.Car{}, ResidentForCarDNE{}
	}
	if desiredCar.ID != "" {
		if cars, err := s.carRepo.SelectWhere(models.Car{ID: desiredCar.ID}); err != nil {
			return models.Car{}, fmt.Errorf("carService.Create: error getting car by id: %w", err)
		} else if len(cars) != 0 {
			return models.Car{}, AlreadyExists{Resource: "a car with this ID: " + desiredCar.ID}
		}
	}

	if cars, err := s.carRepo.SelectWhere(models.Car{LicensePlate: desiredCar.LicensePlate}); err != nil {
		return models.Car{}, fmt.Errorf("carService.createCar error getting car by licensePlate: %w", err)
	} else if len(cars) != 0 {
		return models.Car{}, AlreadyExists{Resource: "a car with this licensePlate " + desiredCar.LicensePlate}
	}

	carID, err := s.carRepo.Create(desiredCar)
	if err != nil {
		return models.Car{}, fmt.Errorf("error creating car with carRepo: %w", err)
	}

	newCar := models.NewCar(carID, desiredCar.ResidentID, desiredCar.LicensePlate, desiredCar.Color, desiredCar.Make, desiredCar.Model, 0)
	return newCar, nil
}
