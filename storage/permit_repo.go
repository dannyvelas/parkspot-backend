package storage

import (
	"github.com/dannyvelas/parkspot-backend/models"
	"github.com/dannyvelas/parkspot-backend/storage/selectopts"
)

type PermitRepo interface {
	SelectWhere(permitFilter models.PermitFilter, selectOpts ...selectopts.SelectOpt) ([]models.Permit, error)
	SelectCountWhere(permitFilter models.PermitFilter, selectOpts ...selectopts.SelectOpt) (int, error)
	GetOne(id int) (models.Permit, error)
	Create(desiredPermit models.Permit) (int, error)
	Delete(id int) error
	Update(patch models.PermitPatch) error
}
