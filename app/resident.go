package app

import (
	"errors"
	"fmt"

	"github.com/dannyvelas/parkspot-backend/authz"
	"github.com/dannyvelas/parkspot-backend/models"
	"github.com/dannyvelas/parkspot-backend/storage"
	"github.com/dannyvelas/parkspot-backend/storage/selectopts"
	"golang.org/x/crypto/bcrypt"
)

type ResidentService struct {
	residentRepo storage.ResidentRepo
}

func NewResidentService(residentRepo storage.ResidentRepo) ResidentService {
	return ResidentService{
		residentRepo: residentRepo,
	}
}

func (s ResidentService) GetAll(actor AccessPayload, limit, page int, search string) (models.ListWithMetadata[models.Resident], error) {
	if authz.ScopeFor(actor.Role, authz.Resident, authz.Read) == authz.None {
		return models.ListWithMetadata[models.Resident]{}, Unauthorized{}
	}

	boundedLimit, offset := getBoundedLimitAndOffset(limit, page)

	allResidents, err := s.residentRepo.SelectWhere(
		models.Resident{},
		selectopts.WithLimitAndOffset(boundedLimit, offset),
		selectopts.WithSearch(search),
	)
	if err != nil {
		return models.ListWithMetadata[models.Resident]{}, fmt.Errorf("resident_service.getAll: Error querying residentRepo: %w", err)
	}

	totalAmount, err := s.residentRepo.SelectCountWhere(models.Resident{}, selectopts.WithSearch(search))
	if err != nil {
		return models.ListWithMetadata[models.Resident]{}, fmt.Errorf("resident_service.getAll: Error getting total amount: %w", err)
	}

	return models.NewListWithMetadata(allResidents, totalAmount), nil
}

func (s ResidentService) GetOne(actor AccessPayload, id string) (models.Resident, error) {
	if authz.ScopeFor(actor.Role, authz.Resident, authz.Read) == authz.None {
		return models.Resident{}, Unauthorized{}
	}

	return s.getOne(id)
}

func (s ResidentService) getOne(id string) (models.Resident, error) {
	resident, err := s.residentRepo.GetOne(id)
	if errors.Is(err, storage.ErrNotFound) {
		return models.Resident{}, NotFound{Resource: "resident"}
	} else if err != nil {
		return models.Resident{}, err
	}

	return resident, nil
}

func (s ResidentService) Update(actor AccessPayload, desiredResident models.Resident) (models.Resident, error) {
	if authz.ScopeFor(actor.Role, authz.Resident, authz.Update) == authz.None {
		return models.Resident{}, Unauthorized{}
	}

	return s.update(desiredResident)
}

func (s ResidentService) update(desiredResident models.Resident) (models.Resident, error) {
	// this check goes here; not in `editResidentValidator` bc this err is mut. exclusive w those errs
	if desiredResident.FirstName == "" && desiredResident.LastName == "" &&
		desiredResident.Phone == "" && desiredResident.Email == "" && desiredResident.Password == "" &&
		desiredResident.UnlimDays == nil && desiredResident.AmtParkingDaysUsed == nil {
		return models.Resident{}, AllEditFieldsEmpty{Fields: "firstName, lastName, phone, email, unlimDays, amtParkingDaysUsed"}
	}

	if err := editResidentValidator(desiredResident); err != nil {
		return models.Resident{}, err
	}

	// if a password is being changed, make sure it is hashed before setting it in db
	if desiredResident.Password != "" {
		hashBytes, err := bcrypt.GenerateFromPassword([]byte(desiredResident.Password), bcrypt.DefaultCost)
		if err != nil {
			return models.Resident{}, fmt.Errorf("residentService.Update: error generating hash for password: %v", err)
		}
		desiredResident.Password = string(hashBytes)
	}

	err := s.residentRepo.Update(desiredResident)
	if errors.Is(err, storage.ErrNotFound) {
		return models.Resident{}, NotFound{Resource: "resident"}
	} else if err != nil {
		return models.Resident{}, fmt.Errorf("residentService.Update: Error updating resident: %w", err)
	}

	resident, err := s.getOne(desiredResident.ID)
	if err != nil {
		return models.Resident{}, err
	}

	return resident, nil
}

func (s ResidentService) IncrementTokenVersion(id string) error {
	return s.residentRepo.IncrementTokenVersion(id)
}

func (s ResidentService) Delete(actor AccessPayload, id string) error {
	if authz.ScopeFor(actor.Role, authz.Resident, authz.Delete) == authz.None {
		return Unauthorized{}
	}

	return s.residentRepo.Delete(id)
}

func (s ResidentService) Create(actor AccessPayload, desiredRes models.Resident) (models.Resident, error) {
	if authz.ScopeFor(actor.Role, authz.Resident, authz.Create) == authz.None {
		return models.Resident{}, Unauthorized{}
	}

	if err := createResidentValidator(desiredRes); err != nil {
		return models.Resident{}, err
	}

	if residents, err := s.residentRepo.SelectWhere(models.Resident{ID: desiredRes.ID}); err != nil {
		return models.Resident{}, fmt.Errorf("resident_service.createResident: error getting resident by id: %w", err)
	} else if len(residents) != 0 {
		return models.Resident{}, AlreadyExists{Resource: "a resident with ID: " + desiredRes.ID}
	}

	if residents, err := s.residentRepo.SelectWhere(models.Resident{Email: desiredRes.Email}); err != nil {
		return models.Resident{}, fmt.Errorf("resident_service.createResident error getting resident by email: %w", err)
	} else if len(residents) != 0 {
		return models.Resident{}, AlreadyExists{Resource: "a resident with this email: " + desiredRes.Email}
	}

	hashBytes, err := bcrypt.GenerateFromPassword([]byte(desiredRes.Password), bcrypt.DefaultCost)
	if err != nil {
		return models.Resident{}, fmt.Errorf("resident_service.createResident: error generating hash: %v", err)
	}
	hashString := string(hashBytes)

	desiredRes.Password = hashString
	err = s.residentRepo.Create(desiredRes)
	if err != nil {
		return models.Resident{}, fmt.Errorf("resident_service.createResident: Error querying residentRepo: %w", err)
	}

	createdRes, err := s.getOne(desiredRes.ID)
	if err != nil {
		return models.Resident{}, fmt.Errorf("error getting resident which was just created: %w", err)
	}

	return createdRes, nil
}
