package storage

import (
	"github.com/dannyvelas/parkspot-backend/models"
)

type AdminRepo interface {
	GetOne(id string) (models.Admin, error)
	Update(patch models.AdminPatch) (models.Admin, error)
	IncrementTokenVersion(id string) error
	Create(desiredAdmin models.Admin) (models.Admin, error)
	Delete(id string) error
}
