package app

import (
	"errors"
	"fmt"
	"strings"

	"github.com/dannyvelas/parkspot-backend/authz"
	"github.com/dannyvelas/parkspot-backend/config"
	"github.com/dannyvelas/parkspot-backend/models"
	"github.com/dannyvelas/parkspot-backend/storage"
	"github.com/dannyvelas/parkspot-backend/storage/selectopts"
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

func (s PermitService) GetAll(actor AccessPayload, status models.Status, limit, page int, reversed bool, search, residentID string) (models.ListWithMetadata[models.Permit], error) {
	switch authz.ScopeFor(actor.Role, authz.Permit, authz.Read) {
	case authz.None:
		return models.ListWithMetadata[models.Permit]{}, Unauthorized{}
	case authz.Own:
		if residentID == "" {
			residentID = actor.ID
		} else if !authz.Owns(actor.ID, residentID) {
			return models.ListWithMetadata[models.Permit]{}, Unauthorized{Message: "cannot view permits of another resident"}
		}
	}

	boundedLimit, offset := getBoundedLimitAndOffset(limit, page)

	var residentFilter models.PermitFilter
	if residentID != "" {
		residentFilter.ResidentID = util.ToPtr(residentID)
	}

	allPermits, err := s.permitRepo.SelectWhere(
		residentFilter,
		selectopts.WithStatus(status),
		selectopts.WithLimitAndOffset(boundedLimit, offset),
		selectopts.WithReversed(reversed),
		selectopts.WithSearch(search),
	)
	if err != nil {
		return models.ListWithMetadata[models.Permit]{}, fmt.Errorf("error getting permits from permit repo: %w", err)
	}

	totalAmount, err := s.permitRepo.SelectCountWhere(
		residentFilter,
		selectopts.WithStatus(status),
		selectopts.WithSearch(search),
	)
	if err != nil {
		return models.ListWithMetadata[models.Permit]{}, fmt.Errorf("error getting total amount from permit repo: %w", err)
	}

	return models.NewListWithMetadata(allPermits, totalAmount), nil
}

func (s PermitService) GetOne(actor AccessPayload, id int) (models.Permit, error) {
	permit, err := s.getOne(id)
	if err != nil {
		return models.Permit{}, err
	}

	scope := authz.ScopeFor(actor.Role, authz.Permit, authz.Read)
	if scope == authz.None || (scope == authz.Own && !authz.Owns(actor.ID, permit.ResidentID)) {
		return models.Permit{}, Unauthorized{Message: "cannot view permit of another resident"}
	}

	return permit, nil
}

func (s PermitService) getOne(id int) (models.Permit, error) {
	permit, err := s.permitRepo.GetOne(id)
	if errors.Is(err, storage.ErrNotFound) {
		return models.Permit{}, NotFound{Resource: "permit"}
	} else if err != nil {
		return models.Permit{}, err
	}

	return permit, nil
}

func (s PermitService) Delete(actor AccessPayload, id int) error {
	if authz.ScopeFor(actor.Role, authz.Permit, authz.Delete) == authz.None {
		return Unauthorized{}
	}

	permit, err := s.permitRepo.GetOne(id)
	if err != nil {
		return err
	}

	if err = s.permitRepo.Delete(id); err != nil {
		return err
	}

	permitLength := int(permit.EndDate.Sub(permit.StartDate).Hours() / 24)
	if permit.AffectsDays {
		err = s.residentRepo.AddToAmtParkingDaysUsed(permit.ResidentID, -permitLength)
		if err != nil {
			return fmt.Errorf("error subtracting amtParkingDaysUsed in residentRepo: %w", err)
		}

		err = s.carService.carRepo.AddToAmtParkingDaysUsed(permit.CarID, -permitLength)
		if err != nil && !errors.Is(err, storage.ErrNotFound) {
			return fmt.Errorf("error subtracting amtParkingDaysUsed in carRepo: %w", err)
		}
		// purposely not returning error if error.Is(err, storage.ErrNotFound)
		// its possible that the car with id of permit.CarID was deleted and no longer exists.
		// unlike a resident deletion, a car deletion does not cascade delete its permits
	}

	return nil
}

func (s PermitService) Create(actor AccessPayload, desiredPermit models.Permit) (models.Permit, error) {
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

	if err := s.validateDates(desiredPermit); err != nil {
		return models.Permit{}, err
	}

	permitLength := util.GetAmtDays(desiredPermit.StartDate, desiredPermit.EndDate)
	resident, err := s.getAndValidateResident(desiredPermit, permitLength)
	if err != nil {
		return models.Permit{}, err
	}

	populatedPermit, err := s.populatePermitCarFields(desiredPermit, *resident.UnlimDays)
	if err != nil {
		return models.Permit{}, err
	}

	populatedPermit.AffectsDays = populatedPermit.ExceptionReason == "" && !*resident.UnlimDays
	createdPermit, err := s.create(populatedPermit)
	if err != nil {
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

	if err := s.permitRepo.Update(patch); err != nil {
		return models.Permit{}, fmt.Errorf("error updating permit from permitRepo: %w", err)
	}

	permit, err := s.getOne(patch.ID)
	if err != nil {
		return models.Permit{}, err
	}

	return permit, nil
}

// helpers
func (s PermitService) populatePermitCarFields(p models.Permit, residentUnlimDays bool) (models.Permit, error) {
	associatedCar, err := s.findCar(p)
	var notFound NotFound
	if !errors.As(err, &notFound) && err != nil {
		return models.Permit{}, err
	}

	if errors.As(err, &notFound) {
		if p.CarID != "" {
			// the caller asked for a specific, pre-existing car that doesn't exist:
			// this is an error, not a signal to create a new car
			return models.Permit{}, CarForPermitDNE{}
		}

		// otherwise, we will create a new car for this permit
		desiredCar := models.Car{ResidentID: p.ResidentID, LicensePlate: p.LicensePlate, Color: p.Color, Make: p.Make, Model: p.Model}
		createdCar, err := s.carService.create(desiredCar)
		if err != nil {
			return models.Permit{}, fmt.Errorf("error creating car: %w", err)
		}

		// record the carID that was used to create this car
		retPermit := p
		retPermit.CarID = createdCar.ID
		return retPermit, nil
	}

	// we found a car that already exists like this in the database, lets use that one
	if err := s.validateCar(p, associatedCar, residentUnlimDays); err != nil {
		return models.Permit{}, err
	}
	// get a snapshot of car and save it into the permit
	p.CarID = associatedCar.ID
	p.LicensePlate = associatedCar.LicensePlate
	p.Color = associatedCar.Color
	p.Make = associatedCar.Make
	p.Model = associatedCar.Model
	return p, nil
}

func (s PermitService) findCar(p models.Permit) (models.Car, error) {
	if p.CarID == "" {
		return s.carService.GetOneByLicensePlate(p.LicensePlate)
	} else {
		return s.carService.getOne(p.CarID)
	}
}

func (s PermitService) validateCar(p models.Permit, c models.Car, residentUnlimDays bool) error {
	// error out if it has active permits during dates requested
	carActivePermitsDuring, err := s.permitRepo.SelectWhere(
		models.PermitFilter{CarID: util.ToPtr(c.ID)},
		selectopts.WithDateIntersect(p.StartDate, p.EndDate),
	)
	if err != nil {
		return fmt.Errorf("error getting active of car during dates in permitRepo: %w", err)
	} else if len(carActivePermitsDuring) != 0 {
		return CarActivePermit{}
	}

	// if this is an exception, or if this resident has unlimited days,
	// there are no more car checks to be performed. so return no errors
	if p.ExceptionReason != "" || residentUnlimDays {
		return nil
	}

	return nil
}

func (s PermitService) getAndValidateResident(desiredPermit models.Permit, permitLength int) (models.Resident, error) {
	residents, err := s.residentRepo.SelectWhere(models.ResidentFilter{ID: util.ToPtr(desiredPermit.ResidentID)})
	if err != nil {
		return models.Resident{}, fmt.Errorf("error getting one from resident repo: %w", err)
	} else if len(residents) == 0 {
		return models.Resident{}, ResidentForPermitDNE{}
	}
	resident := residents[0]

	// if this is an exception, there are no more checks to be performed. so return no errors
	if desiredPermit.ExceptionReason != "" {
		return resident, nil
	}

	if permitLength > config.MaxPermitLength {
		return models.Resident{}, PermitTooLong{MaxDays: config.MaxPermitLength}
	}

	residentActivePermitsDuring, err := s.permitRepo.SelectWhere(
		models.PermitFilter{ResidentID: util.ToPtr(resident.ID)},
		selectopts.WithDateIntersect(desiredPermit.StartDate, desiredPermit.EndDate),
	)
	if err != nil {
		return models.Resident{}, fmt.Errorf("error getting active of resident during dates in permitRepo: %w", err)
	} else if len(residentActivePermitsDuring) >= 2 {
		return models.Resident{}, ResidentTwoActivePermits{}
	}

	if resident.UnlimDays == nil || resident.AmtParkingDaysUsed == nil {
		return models.Resident{}, fmt.Errorf("getAndValidateResident: %w", ErrResidentQuotaFieldsNil)
	}

	if !*resident.UnlimDays {
		if *resident.AmtParkingDaysUsed >= config.MaxParkingDays {
			return models.Resident{}, EntityDaysTooLong{
				Entity:      "resident",
				AmtDaysUsed: *resident.AmtParkingDaysUsed,
				MaxDays:     config.MaxParkingDays,
			}
		} else if *resident.AmtParkingDaysUsed+permitLength > config.MaxParkingDays {
			return models.Resident{}, PermitPlusEntityDaysTooLong{
				Entity:      "resident",
				AmtDaysUsed: *resident.AmtParkingDaysUsed,
				MaxDays:     config.MaxParkingDays,
			}
		}
	}

	return resident, nil
}

func (s PermitService) validateDates(desiredPermit models.Permit) error {
	var errors []string

	if desiredPermit.StartDate.IsZero() {
		errors = append(errors, "startDate cannot be empty")
	}
	if desiredPermit.EndDate.IsZero() {
		errors = append(errors, "endDate cannot be empty")
	}
	if desiredPermit.StartDate.After(desiredPermit.EndDate) {
		errors = append(errors, "startDate cannot be after endDate")
	}
	if desiredPermit.StartDate.Equal(desiredPermit.EndDate) {
		errors = append(errors, "startDate cannot be equal to endDate")
	}

	if len(errors) > 0 {
		return InvalidFields{Message: strings.Join(errors, ". ")}
	}

	return nil
}

func (s PermitService) create(desiredPermit models.Permit) (models.Permit, error) {
	permitLength := util.GetAmtDays(desiredPermit.StartDate, desiredPermit.EndDate)
	if desiredPermit.AffectsDays {
		err := s.residentRepo.AddToAmtParkingDaysUsed(desiredPermit.ResidentID, permitLength)
		if err != nil {
			return models.Permit{}, fmt.Errorf("error adding to amt parking days used in residentRepo: %w", err)
		}

		err = s.carService.carRepo.AddToAmtParkingDaysUsed(desiredPermit.CarID, permitLength)
		if err != nil {
			return models.Permit{}, fmt.Errorf("error adding to amt parking days used in carRepo: %w", err)
		}
	}

	permitID, err := s.permitRepo.Create(desiredPermit)
	if err != nil {
		return models.Permit{}, fmt.Errorf("error create new permit in permitRepo: %w", err)
	}

	newPermit, err := s.permitRepo.GetOne(permitID)
	if err != nil {
		return models.Permit{}, fmt.Errorf("error getting permit after having created it in permitRepo: %w", err)
	}

	return newPermit, nil
}
