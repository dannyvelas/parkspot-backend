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
	if patch.FirstName == nil && patch.LastName == nil && patch.Email == nil &&
		patch.Password == nil && patch.IsPrivileged == nil {
		return models.Admin{}, AllEditFieldsEmpty{Fields: "firstName, lastName, email, password, isPrivileged"}
	}

	// if a password is being changed, make sure it is hashed before setting it in db
	if patch.Password != nil {
		hashBytes, err := bcrypt.GenerateFromPassword([]byte(*patch.Password), bcrypt.DefaultCost)
		if err != nil {
			return models.Admin{}, fmt.Errorf("adminService.Update: error generating hash for password: %v", err)
		}
		patch.Password = util.ToPtr(string(hashBytes))
	}

	admin, err := s.adminRepo.Update(patch)
	if errors.Is(err, storage.ErrNotFound) {
		return models.Admin{}, NotFound{Resource: "admin"}
	} else if errors.Is(err, storage.ErrAlreadyExists) {
		return models.Admin{}, AlreadyExists{Resource: "an admin with this ID or email"}
	} else if err != nil {
		return models.Admin{}, fmt.Errorf("adminService.Update: Error updating admin: %w", err)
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

	hashBytes, err := bcrypt.GenerateFromPassword([]byte(desiredAdmin.Password), bcrypt.DefaultCost)
	if err != nil {
		return models.Admin{}, fmt.Errorf("admin_service.create: error generating hash: %v", err)
	}
	hashString := string(hashBytes)

	desiredAdmin.Password = hashString
	createdAdmin, err := s.adminRepo.Create(desiredAdmin)
	if errors.Is(err, storage.ErrAlreadyExists) {
		return models.Admin{}, AlreadyExists{Resource: "an admin with this ID or email"}
	} else if err != nil {
		return models.Admin{}, fmt.Errorf("admin_service.create: Error querying adminRepo: %w", err)
	}

	return createdAdmin, nil
}
