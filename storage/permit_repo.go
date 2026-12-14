package storage

import (
	"github.com/dannyvelas/parkspot-backend/models"
)

type PermitRepo interface {
	SelectWhere(permitFilter models.PermitFilter, page Page) ([]models.Permit, error)
	SelectCountWhere(permitFilter models.PermitFilter) (int, error)
	GetOne(id int) (models.Permit, error)
	Create(desiredPermit models.Permit) (int, error)
	Delete(id int) error
	Update(patch models.PermitPatch) error
}
