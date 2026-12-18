package storage

import (
	"github.com/dannyvelas/parkspot-backend/models"
)

type PermitCreationPlan struct {
	NewCar        *models.Car
	ExistingCarID string
	Permit        models.Permit
	PermitLength  int
}

type PermitRepo interface {
	SelectWhere(permitFilter models.PermitFilter, page Page) ([]models.Permit, error)
	SelectCountWhere(permitFilter models.PermitFilter) (int, error)
	GetOne(id int) (models.Permit, error)
	Create(plan PermitCreationPlan) (models.Permit, error)
	Delete(id int) error
	Update(patch models.PermitPatch) (models.Permit, error)
}
