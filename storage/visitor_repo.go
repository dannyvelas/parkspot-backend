package storage

import (
	"github.com/dannyvelas/parkspot-backend/models"
)

type VisitorRepo interface {
	SelectWhere(models.VisitorFilter, Page) ([]models.Visitor, error)
	SelectCountWhere(models.VisitorFilter) (int, error)
	Create(desiredVisitor models.Visitor) (string, error)
	Delete(visitorID string) error
	GetOne(visitorID string) (models.Visitor, error)
}
