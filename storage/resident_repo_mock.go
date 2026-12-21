package storage

import (
	"github.com/dannyvelas/parkspot-backend/models"
	"github.com/dannyvelas/parkspot-backend/util"
)

type ResidentRepoMock struct {
	residents []models.Resident
}

func NewResidentRepoMock() ResidentRepoMock {
	return ResidentRepoMock{residents: make([]models.Resident, 0)}
}

func (residentRepoMock *ResidentRepoMock) GetOne(id string) (models.Resident, error) {
	i := util.Find(residentRepoMock.residents, func(resident models.Resident) bool { return resident.ID == id })
	if i < 0 {
		return models.Resident{}, NewNotFound("resident")
	}
	return residentRepoMock.residents[i], nil
}

func (residentRepoMock *ResidentRepoMock) SelectWhere(residentFilter models.ResidentFilter, page Page) ([]models.Resident, error) {
	var residentsFound []models.Resident
	for _, resident := range residentRepoMock.residents {
		if (residentFilter.ID == nil || *residentFilter.ID == resident.ID) &&
			(residentFilter.FirstName == nil || *residentFilter.FirstName == resident.FirstName) &&
			(residentFilter.LastName == nil || *residentFilter.LastName == resident.LastName) &&
			(residentFilter.Phone == nil || *residentFilter.Phone == resident.Phone) &&
			(residentFilter.Email == nil || *residentFilter.Email == resident.Email) {
			residentsFound = append(residentsFound, resident)
		}
	}
	return residentsFound, nil
}

func (residentRepoMock *ResidentRepoMock) SelectCountWhere(residentFilter models.ResidentFilter) (int, error) {
	return len(residentRepoMock.residents), nil
}

func (residentRepoMock *ResidentRepoMock) AddToAmtParkingDaysUsed(id string, days int) error {
	i := util.Find(residentRepoMock.residents, func(resident models.Resident) bool {
		return resident.ID == id
	})
	if i == -1 {
		return NewNotFound("resident")
	}
	resident := &residentRepoMock.residents[i]

	*resident.AmtParkingDaysUsed = *resident.AmtParkingDaysUsed + days
	return nil
}

func (residentRepoMock *ResidentRepoMock) IncrementTokenVersion(id string) error {
	i := util.Find(residentRepoMock.residents, func(resident models.Resident) bool {
		return resident.ID == id
	})
	if i == -1 {
		return NewNotFound("resident")
	}
	resident := &residentRepoMock.residents[i]

	*resident.TokenVersion = *resident.TokenVersion + 1
	return nil
}

func (residentRepoMock *ResidentRepoMock) Create(resident models.Resident) (models.Resident, error) {
	if i := util.Find(residentRepoMock.residents, func(r models.Resident) bool {
		return r.ID == resident.ID || r.Email == resident.Email
	}); i >= 0 {
		return models.Resident{}, NewAlreadyExists("resident id or email")
	}

	// cast *resident.UnlimDays to bool
	if resident.UnlimDays == nil {
		resident.UnlimDays = util.ToPtr(false)
	}

	residentRepoMock.residents = append(residentRepoMock.residents, resident)

	return resident, nil
}

func (residentRepoMock *ResidentRepoMock) Delete(id string) error {
	i := util.Find(residentRepoMock.residents, func(resident models.Resident) bool {
		return resident.ID == id
	})
	if i == -1 {
		return NewNotFound("resident")
	}
	residents := residentRepoMock.residents

	// replace the element at the index you want to delete with the last element
	residents[i] = residents[len(residents)-1]

	// re-size slice to remove the last element
	residentRepoMock.residents = residents[:len(residents)-1]

	return nil
}

func (residentRepoMock *ResidentRepoMock) Update(patch models.ResidentPatch) (models.Resident, error) {
	i := util.Find(residentRepoMock.residents, func(resident models.Resident) bool { return resident.ID == patch.ID })
	if i < 0 {
		return models.Resident{}, NewNotFound("resident")
	}

	if patch.Email != nil {
		if j := util.Find(residentRepoMock.residents, func(r models.Resident) bool {
			return r.Email == *patch.Email && r.ID != patch.ID
		}); j >= 0 {
			return models.Resident{}, NewAlreadyExists("resident email")
		}
	}

	resident := &residentRepoMock.residents[i]
	if patch.FirstName != nil {
		resident.FirstName = *patch.FirstName
	}
	if patch.LastName != nil {
		resident.LastName = *patch.LastName
	}
	if patch.Phone != nil {
		resident.Phone = *patch.Phone
	}
	if patch.Email != nil {
		resident.Email = *patch.Email
	}
	if patch.Password != nil {
		resident.Password = *patch.Password
	}
	if patch.UnlimDays != nil {
		resident.UnlimDays = patch.UnlimDays
	}
	if patch.AmtParkingDaysUsed != nil {
		resident.AmtParkingDaysUsed = patch.AmtParkingDaysUsed
	}
	return *resident, nil
}
