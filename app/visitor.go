package app

import (
	"errors"
	"fmt"

	"github.com/dannyvelas/parkspot-backend/authz"
	"github.com/dannyvelas/parkspot-backend/models"
	"github.com/dannyvelas/parkspot-backend/storage"
	"github.com/dannyvelas/parkspot-backend/storage/selectopts"
	"github.com/dannyvelas/parkspot-backend/util"
)

type VisitorService struct {
	visitorRepo storage.VisitorRepo
}

func NewVisitorService(visitorRepo storage.VisitorRepo) VisitorService {
	return VisitorService{
		visitorRepo: visitorRepo,
	}
}

func (s VisitorService) Get(actor AccessPayload, status models.Status, limit, page int, search, residentID string) (models.ListWithMetadata[models.Visitor], error) {
	switch authz.ScopeFor(actor.Role, authz.Visitor, authz.Read) {
	case authz.None:
		return models.ListWithMetadata[models.Visitor]{}, Unauthorized{}
	case authz.Own:
		if residentID == "" {
			residentID = actor.ID
		} else if !authz.Owns(actor.ID, residentID) {
			return models.ListWithMetadata[models.Visitor]{}, Unauthorized{Message: "cannot view visitors of another resident"}
		}
	}

	boundedLimit, offset := getBoundedLimitAndOffset(limit, page)

	var residentFilter models.VisitorFilter
	if residentID != "" {
		residentFilter.ResidentID = util.ToPtr(residentID)
	}

	allVisitors, err := s.visitorRepo.SelectWhere(
		residentFilter,
		selectopts.WithStatus(status),
		selectopts.WithSearch(search),
		selectopts.WithLimitAndOffset(boundedLimit, offset),
	)
	if err != nil {
		return models.ListWithMetadata[models.Visitor]{}, fmt.Errorf("error getting all visitors from visitor repo: %w", err)
	}

	totalAmount, err := s.visitorRepo.SelectCountWhere(
		residentFilter,
		selectopts.WithStatus(status),
		selectopts.WithSearch(search),
	)
	if err != nil {
		return models.ListWithMetadata[models.Visitor]{}, fmt.Errorf("error getting count of all visitors from visitor repo: %w", err)
	}

	return models.NewListWithMetadata(allVisitors, totalAmount), nil
}

func (s VisitorService) getOne(id string) (models.Visitor, error) {
	visitor, err := s.visitorRepo.GetOne(id)
	if errors.Is(err, storage.ErrNotFound) {
		return models.Visitor{}, NotFound{Resource: "visitor"}
	} else if err != nil {
		return models.Visitor{}, err
	}

	return visitor, nil
}

func (s VisitorService) Create(actor AccessPayload, desiredVisitor models.Visitor) (models.Visitor, error) {
	switch authz.ScopeFor(actor.Role, authz.Visitor, authz.Create) {
	case authz.None:
		return models.Visitor{}, Unauthorized{}
	case authz.Own:
		if desiredVisitor.ResidentID == "" {
			desiredVisitor.ResidentID = actor.ID
		} else if !authz.Owns(actor.ID, desiredVisitor.ResidentID) {
			return models.Visitor{}, Unauthorized{Message: "cannot create a visitor for another resident"}
		}
	case authz.Any:
		if desiredVisitor.ResidentID == "" {
			return models.Visitor{}, InvalidFields{Message: "One or more missing fields: residentID"}
		}
	}

	if err := createVisitorValidator.run(desiredVisitor); err != nil {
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

func (s VisitorService) Delete(actor AccessPayload, id string) error {
	visitor, err := s.getOne(id)
	if err != nil {
		return err
	}

	scope := authz.ScopeFor(actor.Role, authz.Visitor, authz.Delete)
	if scope == authz.None || (scope == authz.Own && !authz.Owns(actor.ID, visitor.ResidentID)) {
		return Unauthorized{Message: "cannot delete visitor of another resident"}
	}

	return s.visitorRepo.Delete(id)
}
