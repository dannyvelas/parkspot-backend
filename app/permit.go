package app

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/dannyvelas/parkspot-backend/authz"
	"github.com/dannyvelas/parkspot-backend/config"
	"github.com/dannyvelas/parkspot-backend/models"
	"github.com/dannyvelas/parkspot-backend/storage"
	"github.com/dannyvelas/parkspot-backend/util"
)

type PermitService struct {
	permitRepo   storage.PermitRepo
	residentRepo storage.ResidentRepo
	carService   CarService
}

func NewPermitService(permitRepo storage.PermitRepo, residentRepo storage.ResidentRepo, carService CarService) PermitService {
	return PermitService{
		permitRepo:   permitRepo,
		residentRepo: residentRepo,
		carService:   carService,
	}
}

type CreatePermitRequest struct {
	ResidentID      string    `json:"residentID"`
	CarID           string    `json:"carID"`
	LicensePlate    string    `json:"licensePlate"`
	Color           string    `json:"color"`
	Make            string    `json:"make"`
	Model           string    `json:"model"`
	StartDate       time.Time `json:"startDate"`
	EndDate         time.Time `json:"endDate"`
	ExceptionReason string    `json:"exceptionReason,omitempty"`
}

func (s PermitService) GetAll(actor AccessPayload, filter models.PermitFilter, pagination Pagination) (models.ListWithMetadata[models.Permit], error) {
	switch authz.ScopeFor(actor.Role, authz.Permit, authz.Read) {
	case authz.None:
		return models.ListWithMetadata[models.Permit]{}, Unauthorized{}
	case authz.Own:
		if filter.ResidentID == nil {
			filter.ResidentID = util.ToPtr(actor.ID)
		} else if !authz.Owns(actor.ID, *filter.ResidentID) {
			return models.ListWithMetadata[models.Permit]{}, Unauthorized{Message: "cannot view permits of another resident"}
		}
	}

	boundedLimit, offset := getBoundedLimitAndOffset(pagination.Limit, pagination.Page)
	pg := storage.Page{Limit: boundedLimit, Offset: offset, Reversed: pagination.Reversed}

	allPermits, err := s.permitRepo.SelectWhere(filter, pg)
	if err != nil {
		return models.ListWithMetadata[models.Permit]{}, fmt.Errorf("error getting permits from permit repo: %w", err)
	}

	totalAmount, err := s.permitRepo.SelectCountWhere(filter)
	if err != nil {
		return models.ListWithMetadata[models.Permit]{}, fmt.Errorf("error getting total amount from permit repo: %w", err)
	}

	return models.NewListWithMetadata(allPermits, totalAmount), nil
}

func (s PermitService) GetOne(actor AccessPayload, id int) (models.Permit, error) {
	permit, err := s.permitRepo.GetOne(id)
	if errors.Is(err, storage.ErrNotFound) {
		return models.Permit{}, NotFound{Resource: "permit"}
	} else if err != nil {
		return models.Permit{}, err
	}

	scope := authz.ScopeFor(actor.Role, authz.Permit, authz.Read)
	if scope == authz.None || (scope == authz.Own && !authz.Owns(actor.ID, permit.ResidentID)) {
		return models.Permit{}, Unauthorized{Message: "cannot view permit of another resident"}
	}

	return permit, nil
}

func (s PermitService) Delete(actor AccessPayload, id int) error {
	if authz.ScopeFor(actor.Role, authz.Permit, authz.Delete) == authz.None {
		return Unauthorized{}
	}

	if err := s.permitRepo.Delete(id); errors.Is(err, storage.ErrNotFound) {
		return NotFound{Resource: "permit"}
	} else if err != nil {
		return err
	}

	return nil
}

func (s PermitService) Create(actor AccessPayload, desiredPermit CreatePermitRequest) (models.Permit, error) {
	switch authz.ScopeFor(actor.Role, authz.Permit, authz.Create) {
	case authz.None:
		return models.Permit{}, Unauthorized{}
	case authz.Own:
		if desiredPermit.ExceptionReason != "" {
			return models.Permit{}, Unauthorized{Message: "cannot request a permit with an exception"}
		}
		if desiredPermit.ResidentID == "" {
			desiredPermit.ResidentID = actor.ID
		} else if !authz.Owns(actor.ID, desiredPermit.ResidentID) {
			return models.Permit{}, Unauthorized{Message: "cannot request a permit for another resident"}
		}
	case authz.Any:
		if desiredPermit.ResidentID == "" {
			return models.Permit{}, InvalidFields{Message: "One or more missing fields: residentID"}
		}
	}

	if err := s.validateDates(desiredPermit.StartDate, desiredPermit.EndDate); err != nil {
		return models.Permit{}, err
	}

	permitLength := util.GetAmtDays(desiredPermit.StartDate, desiredPermit.EndDate)
	if desiredPermit.ExceptionReason == "" && permitLength > config.MaxPermitLength {
		return models.Permit{}, PermitTooLong{MaxDays: config.MaxPermitLength}
	}

	plan, err := s.buildPermitCreationPlan(desiredPermit)
	if err != nil {
		return models.Permit{}, err
	}

	createdPermit, err := s.permitRepo.Create(plan)
	if errors.Is(err, storage.ErrReferenceNotFound) {
		return models.Permit{}, ResidentForPermitDNE{}
	} else if errors.Is(err, storage.ErrAlreadyExists) && plan.NewCar != nil {
		return models.Permit{}, AlreadyExists{Resource: "a car with this licensePlate " + plan.NewCar.LicensePlate}
	} else if errors.Is(err, storage.ErrResidentTooManyActivePermits) {
		return models.Permit{}, ResidentTwoActivePermits{}
	} else if daysExceeded := (storage.ResidentDaysExceeded{}); errors.As(err, &daysExceeded) {
		if daysExceeded.AmtDaysUsed >= config.MaxParkingDays {
			return models.Permit{}, EntityDaysTooLong{
				Entity:      "resident",
				AmtDaysUsed: daysExceeded.AmtDaysUsed,
				MaxDays:     config.MaxParkingDays,
			}
		}
		return models.Permit{}, PermitPlusEntityDaysTooLong{
			Entity:      "resident",
			AmtDaysUsed: daysExceeded.AmtDaysUsed,
			MaxDays:     config.MaxParkingDays,
		}
	} else if err != nil {
		return models.Permit{}, fmt.Errorf("error creating permit in permitservice: %w", err)
	}

	return createdPermit, nil
}

func (s PermitService) Update(actor AccessPayload, patch models.PermitPatch) (models.Permit, error) {
	if authz.ScopeFor(actor.Role, authz.Permit, authz.Update) == authz.None {
		return models.Permit{}, Unauthorized{}
	}

	if patch.LicensePlate == nil && patch.Color == nil && patch.Make == nil && patch.Model == nil {
		return models.Permit{}, AllEditFieldsEmpty{Fields: "licensePlate, color, make, model"}
	}
	errs := carFormatErrors(carFields{
		licensePlate: util.Deref(patch.LicensePlate),
		color:        util.Deref(patch.Color),
		make:         util.Deref(patch.Make),
		model:        util.Deref(patch.Model),
	})
	if len(errs) != 0 {
		return models.Permit{}, InvalidFields{Message: strings.Join(errs, ". ")}
	}

	permit, err := s.permitRepo.Update(patch)
	if errors.Is(err, storage.ErrNotFound) {
		return models.Permit{}, NotFound{Resource: "permit"}
	} else if err != nil {
		return models.Permit{}, fmt.Errorf("error updating permit from permitRepo: %w", err)
	}

	return permit, nil
}

// helpers
func (s PermitService) buildPermitCreationPlan(desiredPermit CreatePermitRequest) (storage.PermitCreationPlan, error) {
	associatedCar, err := s.findCar(desiredPermit)
	var notFound NotFound
	if !errors.As(err, &notFound) && err != nil {
		return storage.PermitCreationPlan{}, err
	}

	permitLength := util.GetAmtDays(desiredPermit.StartDate, desiredPermit.EndDate)
	permit := models.Permit{
		ResidentID:      desiredPermit.ResidentID,
		StartDate:       desiredPermit.StartDate,
		EndDate:         desiredPermit.EndDate,
		ExceptionReason: desiredPermit.ExceptionReason,
	}

	if errors.As(err, &notFound) {
		if desiredPermit.CarID != "" {
			// the caller asked for a specific, pre-existing car that doesn't exist:
			// this is an error, not a signal to create a new car
			return storage.PermitCreationPlan{}, CarForPermitDNE{}
		}

		// otherwise, we will create a new car for this permit
		desiredCar := models.Car{ResidentID: desiredPermit.ResidentID, LicensePlate: desiredPermit.LicensePlate, Color: desiredPermit.Color, Make: desiredPermit.Make, Model: desiredPermit.Model}
		if err := createCarValidator(desiredCar); err != nil {
			return storage.PermitCreationPlan{}, err
		}

		permit.LicensePlate = desiredPermit.LicensePlate
		permit.Color = desiredPermit.Color
		permit.Make = desiredPermit.Make
		permit.Model = desiredPermit.Model
		return storage.PermitCreationPlan{NewCar: &desiredCar, Permit: permit, PermitLength: permitLength}, nil
	}

	// we found a car that already exists like this in the database, lets use that one
	// get a snapshot of car and save it into the permit
	permit.LicensePlate = associatedCar.LicensePlate
	permit.Color = associatedCar.Color
	permit.Make = associatedCar.Make
	permit.Model = associatedCar.Model
	return storage.PermitCreationPlan{Permit: permit, PermitLength: permitLength}, nil
}

func (s PermitService) findCar(desiredPermit CreatePermitRequest) (models.Car, error) {
	if desiredPermit.CarID == "" {
		return s.carService.GetOneByLicensePlate(desiredPermit.ResidentID, desiredPermit.LicensePlate)
	} else {
		return s.carService.getOne(desiredPermit.CarID)
	}
}

func (s PermitService) validateDates(startDate, endDate time.Time) error {
	var errors []string

	if startDate.IsZero() {
		errors = append(errors, "startDate cannot be empty")
	}
	if endDate.IsZero() {
		errors = append(errors, "endDate cannot be empty")
	}
	if startDate.After(endDate) {
		errors = append(errors, "startDate cannot be after endDate")
	}
	if startDate.Equal(endDate) {
		errors = append(errors, "startDate cannot be equal to endDate")
	}

	if len(errors) > 0 {
		return InvalidFields{Message: strings.Join(errors, ". ")}
	}

	return nil
}
