package storage

import (
	"github.com/dannyvelas/parkspot-backend/models"
)

type ResidentRepo interface {
	GetOne(id string) (models.Resident, error)
	SelectWhere(residentFilter models.ResidentFilter, page Page) ([]models.Resident, error)
	SelectCountWhere(residentFilter models.ResidentFilter) (int, error)
	AddToAmtParkingDaysUsed(id string, days int) error
	Create(resident models.Resident) (models.Resident, error)
	Delete(residentID string) error
	Update(patch models.ResidentPatch) (models.Resident, error)
	IncrementTokenVersion(id string) error
}
