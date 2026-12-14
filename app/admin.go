package app

import (
	"errors"
	"fmt"

	"github.com/dannyvelas/parkspot-backend/models"
	"github.com/dannyvelas/parkspot-backend/storage"
	"github.com/dannyvelas/parkspot-backend/util"
	"golang.org/x/crypto/bcrypt"
)

type AdminService struct {
	adminRepo storage.AdminRepo
}

func NewAdminService(adminRepo storage.AdminRepo) AdminService {
	return AdminService{
		adminRepo: adminRepo,
	}
}

func (s AdminService) GetOne(id string) (models.Admin, error) {
	admin, err := s.adminRepo.GetOne(id)
	if errors.Is(err, storage.ErrNotFound) {
		return models.Admin{}, NotFound{Resource: "admin"}
	} else if err != nil {
		return models.Admin{}, err
	}

	return admin, nil
}

func (s AdminService) Update(patch models.AdminPatch) (models.Admin, error) {
	// if a password is being changed, make sure it is hashed before setting it in db
	if patch.Password != nil {
		hashBytes, err := bcrypt.GenerateFromPassword([]byte(*patch.Password), bcrypt.DefaultCost)
		if err != nil {
			return models.Admin{}, fmt.Errorf("adminService.Update: error generating hash for password: %v", err)
		}
		patch.Password = util.ToPtr(string(hashBytes))
	}

	err := s.adminRepo.Update(patch)
	if err != nil {
		return models.Admin{}, fmt.Errorf("adminService.Update: Error updating admin: %w", err)
	}

	admin, err := s.GetOne(patch.ID)
	if err != nil {
		return models.Admin{}, err
	}

	return admin, nil
}

func (s AdminService) IncrementTokenVersion(id string) error {
	return s.adminRepo.IncrementTokenVersion(id)
}

func (s AdminService) Create(desiredAdmin models.Admin) (models.Admin, error) {
	if err := createAdminValidator(desiredAdmin); err != nil {
		return models.Admin{}, err
	}

	// make sure admin doesn't already exist
	if _, err := s.adminRepo.GetOne(desiredAdmin.ID); err != nil && !errors.Is(err, storage.ErrNotFound) {
		return models.Admin{}, fmt.Errorf("admin_service.createAdmin: error getting admin by id: %w", err)
	} else if err == nil {
		return models.Admin{}, AlreadyExists{Resource: "an admin with ID: " + desiredAdmin.ID}
	}

	// TODO: check for duplicate email here

	hashBytes, err := bcrypt.GenerateFromPassword([]byte(desiredAdmin.Password), bcrypt.DefaultCost)
	if err != nil {
		return models.Admin{}, fmt.Errorf("admin_service.create: error generating hash: %v", err)
	}
	hashString := string(hashBytes)

	desiredAdmin.Password = hashString
	err = s.adminRepo.Create(desiredAdmin)
	if err != nil {
		return models.Admin{}, fmt.Errorf("admin_service.createAdmin: Error querying adminRepo: %w", err)
	}

	createdAdmin, err := s.GetOne(desiredAdmin.ID)
	if err != nil {
		return models.Admin{}, fmt.Errorf("error getting admin which was just created: %w", err)
	}

	return createdAdmin, nil
}
