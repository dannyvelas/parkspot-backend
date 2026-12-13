package app

import (
	"errors"
	"fmt"

	"github.com/dannyvelas/parkspot-backend/authz"
	"github.com/dannyvelas/parkspot-backend/models"
	"github.com/dannyvelas/parkspot-backend/storage"
	"github.com/dannyvelas/parkspot-backend/storage/selectopts"
	"github.com/dannyvelas/parkspot-backend/util"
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

func (s CarService) GetAll(actor AccessPayload, limit, page int, reversed bool, search, residentID string) (models.ListWithMetadata[models.Car], error) {
	switch authz.ScopeFor(actor.Role, authz.Car, authz.Read) {
	case authz.None:
		return models.ListWithMetadata[models.Car]{}, Unauthorized{}
	case authz.Own:
		if residentID == "" {
			residentID = actor.ID
		} else if !authz.Owns(actor.ID, residentID) {
			return models.ListWithMetadata[models.Car]{}, Unauthorized{Message: "cannot view cars of another resident"}
		}
	}

	boundedLimit, offset := getBoundedLimitAndOffset(limit, page)

	var residentFilter models.CarFilter
	if residentID != "" {
		residentFilter.ResidentID = util.ToPtr(residentID)
	}

	allCars, err := s.carRepo.SelectWhere(
		residentFilter,
		selectopts.WithLimitAndOffset(boundedLimit, offset),
		selectopts.WithReversed(reversed),
		selectopts.WithSearch(search),
	)
	if err != nil {
		return models.ListWithMetadata[models.Car]{}, fmt.Errorf("error getting cars from car repo: %w", err)
	}

	totalAmount, err := s.carRepo.SelectCountWhere(
		residentFilter,
		selectopts.WithSearch(search),
	)
	if err != nil {
		return models.ListWithMetadata[models.Car]{}, fmt.Errorf("error getting total amount from car repo: %w", err)
	}

	return models.NewListWithMetadata(allCars, totalAmount), nil
}

func (s CarService) GetOne(actor AccessPayload, id string) (models.Car, error) {
	car, err := s.getOne(id)
	if err != nil {
		return models.Car{}, err
	}

	scope := authz.ScopeFor(actor.Role, authz.Car, authz.Read)
	if scope == authz.None || (scope == authz.Own && !authz.Owns(actor.ID, car.ResidentID)) {
		return models.Car{}, Unauthorized{Message: "cannot view car of another resident"}
	}

	return car, nil
}

func (s CarService) getOne(id string) (models.Car, error) {
	car, err := s.carRepo.GetOne(id)
	if errors.Is(err, storage.ErrNotFound) {
		return models.Car{}, NotFound{Resource: "car"}
	} else if err != nil {
		return models.Car{}, err
	}

	return car, nil
}

func (s CarService) GetOneByLicensePlate(licensePlate string) (models.Car, error) {
	car, err := s.carRepo.GetOneByLicensePlate(licensePlate)
	if errors.Is(err, storage.ErrNotFound) {
		return models.Car{}, NotFound{Resource: "car"}
	} else if err != nil {
		return models.Car{}, err
	}

	return car, nil
}

func (s CarService) Delete(actor AccessPayload, id string) error {
	car, err := s.getOne(id)
	if err != nil {
		return err
	}

	scope := authz.ScopeFor(actor.Role, authz.Car, authz.Delete)
	if scope == authz.None || (scope == authz.Own && !authz.Owns(actor.ID, car.ResidentID)) {
		return Unauthorized{Message: "cannot delete car of another resident"}
	}

	return s.carRepo.Delete(id)
}

func (s CarService) Update(actor AccessPayload, patch models.CarPatch) (models.Car, error) {
	existingCar, err := s.getOne(patch.ID)
	if err != nil {
		return models.Car{}, err
	}

	scope := authz.ScopeFor(actor.Role, authz.Car, authz.Update)
	if scope == authz.None || (scope == authz.Own && !authz.Owns(actor.ID, existingCar.ResidentID)) {
		return models.Car{}, Unauthorized{Message: "cannot edit car of another resident"}
	}
	if scope == authz.Own && patch.AmtParkingDaysUsed != nil {
		return models.Car{}, Unauthorized{Message: "cannot set a car's amtParkingDaysUsed"}
	}

	if patch.LicensePlate == nil && patch.Color == nil && patch.Make == nil && patch.Model == nil && patch.AmtParkingDaysUsed == nil {
		return models.Car{}, AllEditFieldsEmpty{Fields: "licensePlate, color, make, model, amtParkingDaysUsed"}
	}
	if err := editCarValidator(models.Car{
		LicensePlate:       util.Deref(patch.LicensePlate),
		Color:              util.Deref(patch.Color),
		Make:               util.Deref(patch.Make),
		Model:              util.Deref(patch.Model),
		AmtParkingDaysUsed: patch.AmtParkingDaysUsed,
	}); err != nil {
		return models.Car{}, err
	}

	// if license plate is being updated to a new one, make sure it's unique
	if patch.LicensePlate != nil && *patch.LicensePlate != "" {
		if cars, err := s.carRepo.SelectWhere(models.CarFilter{LicensePlate: patch.LicensePlate}); err != nil {
			return models.Car{}, fmt.Errorf("car_service.update error getting car by license plate: %w", err)
		} else if len(cars) != 0 && cars[0].ID != patch.ID {
			// it's possible that the car we found with the same licensePlate in the database is the car we're currently updating
			// in this case, don't raise an error
			return models.Car{}, AlreadyExists{Resource: "a car with this licensePlate " + *patch.LicensePlate}
		}
	}

	if err := s.carRepo.Update(patch); errors.Is(err, storage.ErrNotFound) {
		return models.Car{}, NotFound{Resource: "car"}
	} else if err != nil {
		return models.Car{}, fmt.Errorf("error updating car from carRepo: %w", err)
	}

	car, err := s.getOne(patch.ID)
	if err != nil {
		return models.Car{}, err
	}

	return car, nil
}

func (s CarService) Create(actor AccessPayload, desiredCar models.Car) (models.Car, error) {
	switch authz.ScopeFor(actor.Role, authz.Car, authz.Create) {
	case authz.None:
		return models.Car{}, Unauthorized{}
	case authz.Own:
		if desiredCar.ResidentID == "" {
			desiredCar.ResidentID = actor.ID
		} else if !authz.Owns(actor.ID, desiredCar.ResidentID) {
			return models.Car{}, Unauthorized{Message: "cannot create a car for another resident"}
		}
	case authz.Any:
		if desiredCar.ResidentID == "" {
			return models.Car{}, InvalidFields{Message: "One or more missing fields: residentID"}
		}
	}

	return s.create(desiredCar)
}

func (s CarService) create(desiredCar models.Car) (models.Car, error) {
	if err := createCarValidator(desiredCar); err != nil {
		return models.Car{}, err
	}
	if residents, err := s.residentRepo.SelectWhere(models.ResidentFilter{ID: util.ToPtr(desiredCar.ResidentID)}); err != nil {
		return models.Car{}, fmt.Errorf("carService.Create: error getting resident by id: %w", err)
	} else if len(residents) == 0 {
		return models.Car{}, ResidentForCarDNE{}
	}
	if desiredCar.ID != "" {
		var notFound NotFound
		if _, err := s.getOne(desiredCar.ID); err == nil {
			return models.Car{}, AlreadyExists{Resource: "a car with this ID: " + desiredCar.ID}
		} else if !errors.As(err, &notFound) {
			return models.Car{}, fmt.Errorf("carService.Create: error checking for existing car by id: %w", err)
		}
	}

	if cars, err := s.carRepo.SelectWhere(models.CarFilter{LicensePlate: util.ToPtr(desiredCar.LicensePlate)}); err != nil {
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
