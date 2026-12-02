package app

import (
	"errors"
	"fmt"

	"github.com/dannyvelas/parkspot-backend/models"
	"github.com/dannyvelas/parkspot-backend/models/validator"
	"github.com/dannyvelas/parkspot-backend/storage"
	"github.com/dannyvelas/parkspot-backend/storage/selectopts"
)

type VisitorService struct {
	visitorRepo storage.VisitorRepo
}

func NewVisitorService(visitorRepo storage.VisitorRepo) VisitorService {
	return VisitorService{
		visitorRepo: visitorRepo,
	}
}

func (s VisitorService) Get(status models.Status, limit, page int, search, residentID string) (models.ListWithMetadata[models.Visitor], error) {
	boundedLimit, offset := getBoundedLimitAndOffset(limit, page)

	allVisitors, err := s.visitorRepo.SelectWhere(
		models.Visitor{ResidentID: residentID},
		selectopts.WithStatus(status),
		selectopts.WithSearch(search),
		selectopts.WithLimitAndOffset(boundedLimit, offset),
	)
	if err != nil {
		return models.ListWithMetadata[models.Visitor]{}, fmt.Errorf("error getting all visitors from visitor repo: %w", err)
	}

	totalAmount, err := s.visitorRepo.SelectCountWhere(
		models.Visitor{ResidentID: residentID},
		selectopts.WithStatus(status),
		selectopts.WithSearch(search),
	)
	if err != nil {
		return models.ListWithMetadata[models.Visitor]{}, fmt.Errorf("error getting count of all visitors from visitor repo: %w", err)
	}

	return models.NewListWithMetadata(allVisitors, totalAmount), nil
}

func (s VisitorService) GetOne(id string) (models.Visitor, error) {
	visitor, err := s.visitorRepo.GetOne(id)
	if errors.Is(err, storage.NotFound) {
		return models.Visitor{}, NotFound{Resource: "visitor"}
	} else if err != nil {
		return models.Visitor{}, err
	}

	return visitor, nil
}

func (s VisitorService) Create(desiredVisitor models.Visitor) (models.Visitor, error) {
	if err := validator.CreateVisitor.Run(desiredVisitor); err != nil {
		return models.Visitor{}, err
	}

	visitorID, err := s.visitorRepo.Create(desiredVisitor)
	if err != nil {
		return models.Visitor{}, fmt.Errorf("error creating visitor in visitor repo: %w", err)
	}

	visitor, err := s.visitorRepo.GetOne(visitorID)
	if err != nil {
		return models.Visitor{}, fmt.Errorf("error getting visitor after creating in visitor repo: %w", err)
	}

	return visitor, nil
}

func (s VisitorService) Delete(id string) error {
	return s.visitorRepo.Delete(id)
}
