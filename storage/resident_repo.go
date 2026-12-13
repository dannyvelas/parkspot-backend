package storage

import (
	"github.com/dannyvelas/parkspot-backend/models"
	"github.com/dannyvelas/parkspot-backend/storage/selectopts"
)

type ResidentRepo interface {
	GetOne(id string) (models.Resident, error)
	SelectWhere(residentFilter models.ResidentFilter, selectOpts ...selectopts.SelectOpt) ([]models.Resident, error)
	SelectCountWhere(residentFilter models.ResidentFilter, selectOpts ...selectopts.SelectOpt) (int, error)
	AddToAmtParkingDaysUsed(id string, days int) error
	Create(resident models.Resident) error
	Delete(residentID string) error
	Update(patch models.ResidentPatch) error
	IncrementTokenVersion(id string) error
}
