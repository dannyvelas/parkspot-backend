package storage

import (
	"time"

	"github.com/dannyvelas/parkspot-backend/models"
)

//sumtype:decl
type PermitCar interface {
	permitCar()
}

type ExistingCar struct {
	CarID string
}

func (ExistingCar) permitCar() {}

type CarToCreate struct {
	LicensePlate, Color, Make, Model string
}

func (CarToCreate) permitCar() {}

type PermitCreationPlan struct {
	AssociatedCar   PermitCar
	ResidentID      string
	StartDate       time.Time
	EndDate         time.Time
	ExceptionReason string
	PermitLength    int
}

type PermitRepo interface {
	SelectWhere(permitFilter models.PermitFilter, page Page) ([]models.Permit, error)
	SelectCountWhere(permitFilter models.PermitFilter) (int, error)
	GetOne(id int) (models.Permit, error)
	Create(plan PermitCreationPlan) (models.Permit, error)
	Delete(id int) error
	Update(patch models.PermitPatch) (models.Permit, error)
}
