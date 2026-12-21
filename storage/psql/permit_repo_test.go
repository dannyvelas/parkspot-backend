package psql

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/dannyvelas/parkspot-backend/models"
	"github.com/dannyvelas/parkspot-backend/storage"
	"github.com/dannyvelas/parkspot-backend/util"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
	"github.com/testcontainers/testcontainers-go"
)

type permitRepoTestSuite struct {
	suite.Suite
	container testcontainers.Container
	database  Database
}

func TestPermitRepo(t *testing.T) {
	suite.Run(t, new(permitRepoTestSuite))
}

func (suite *permitRepoTestSuite) SetupSuite() {
	container, database, err := NewSandboxDatabase()
	if err != nil {
		suite.T().Fatalf("error getting sandbox database: %v", err)
	}
	suite.container = container
	suite.database = database

	if _, err := database.ResidentRepo().Create(models.TestResident); err != nil {
		suite.TearDownSuite()
		suite.T().Fatalf("tearing down because failed to create resident: %v", err)
	}
}

func (suite *permitRepoTestSuite) TearDownSuite() {
	if err := suite.container.Terminate(context.Background()); err != nil {
		require.NoError(suite.T(), fmt.Errorf("error tearing down container: %v", err))
	}
}

func (suite *permitRepoTestSuite) TearDownTest() {
	if err := suite.database.ResetTables("permit", "car"); err != nil {
		suite.T().Fatalf("encountered error resetting tables in-between tests: %v", err)
	}
}

func (suite *permitRepoTestSuite) TestCreate_RollsBackCarOnPermitInsertFailure() {
	startDate := time.Now()
	plan := storage.PermitCreationPlan{
		NewCar: &models.Car{ResidentID: models.TestResident.ID, LicensePlate: "txlp1", Color: "color", Make: "make", Model: "model"},
		// the permit's ResidentID is deliberately different from (and nonexistent, unlike)
		// NewCar's, so the car insert succeeds but the permit insert fails on its own FK
		// violation. in production these would always match; here they're split on purpose,
		// to prove the earlier, already-succeeded car insert gets rolled back too.
		Permit: models.Permit{
			ResidentID:   "ZZZZZZZZ",
			LicensePlate: "txlp1",
			Color:        "color",
			Make:         "make",
			Model:        "model",
			StartDate:    startDate,
			EndDate:      startDate.Add(24 * time.Hour),
		},
		PermitLength: 1,
	}

	_, err := suite.database.PermitRepo().Create(plan)
	require.Error(suite.T(), err)

	cars, err := suite.database.CarRepo().SelectWhere(models.CarFilter{LicensePlate: util.ToPtr("txlp1")}, storage.Page{})
	require.NoError(suite.T(), err)
	require.Empty(suite.T(), cars, "a car inserted inside a transaction whose later permit insert fails should be rolled back")
}

func (suite *permitRepoTestSuite) TestCreate_CommitsOnSuccess() {
	startDate := time.Now()
	plan := storage.PermitCreationPlan{
		NewCar: &models.Car{ResidentID: models.TestResident.ID, LicensePlate: "txlp2", Color: "color", Make: "make", Model: "model"},
		Permit: models.Permit{
			ResidentID:   models.TestResident.ID,
			LicensePlate: "txlp2",
			Color:        "color",
			Make:         "make",
			Model:        "model",
			StartDate:    startDate,
			EndDate:      startDate.Add(24 * time.Hour),
			AffectsDays:  true,
		},
		PermitLength: 1,
	}

	createdPermit, err := suite.database.PermitRepo().Create(plan)
	require.NoError(suite.T(), err)
	require.NotEmpty(suite.T(), createdPermit.CarID)

	cars, err := suite.database.CarRepo().SelectWhere(models.CarFilter{LicensePlate: util.ToPtr("txlp2")}, storage.Page{})
	require.NoError(suite.T(), err)
	require.Len(suite.T(), cars, 1)
	require.Equal(suite.T(), createdPermit.CarID, cars[0].ID)
}

func (suite *permitRepoTestSuite) TestCreate_OverlappingCarDates_ReturnsCarActivePermit() {
	startDate := time.Now()
	firstPlan := storage.PermitCreationPlan{
		NewCar: &models.Car{ResidentID: models.TestResident.ID, LicensePlate: "txlp5", Color: "color", Make: "make", Model: "model"},
		Permit: models.Permit{
			ResidentID:   models.TestResident.ID,
			LicensePlate: "txlp5",
			Color:        "color",
			Make:         "make",
			Model:        "model",
			StartDate:    startDate,
			EndDate:      startDate.Add(72 * time.Hour),
		},
		PermitLength: 3,
	}
	firstPermit, err := suite.database.PermitRepo().Create(firstPlan)
	require.NoError(suite.T(), err)

	// second permit's dates overlap the first's, for the same car
	secondPlan := storage.PermitCreationPlan{
		ExistingCarID: firstPermit.CarID,
		Permit: models.Permit{
			ResidentID:   models.TestResident.ID,
			LicensePlate: "txlp5",
			Color:        "color",
			Make:         "make",
			Model:        "model",
			StartDate:    startDate.Add(24 * time.Hour),
			EndDate:      startDate.Add(96 * time.Hour),
		},
		PermitLength: 3,
	}
	_, err = suite.database.PermitRepo().Create(secondPlan)
	require.ErrorIs(suite.T(), err, storage.ErrCarActivePermit)
}

func (suite *permitRepoTestSuite) TestCreate_NonOverlappingCarDates_Positive() {
	startDate := time.Now()
	firstPlan := storage.PermitCreationPlan{
		NewCar: &models.Car{ResidentID: models.TestResident.ID, LicensePlate: "txlp6", Color: "color", Make: "make", Model: "model"},
		Permit: models.Permit{
			ResidentID:   models.TestResident.ID,
			LicensePlate: "txlp6",
			Color:        "color",
			Make:         "make",
			Model:        "model",
			StartDate:    startDate,
			EndDate:      startDate.Add(24 * time.Hour),
		},
		PermitLength: 1,
	}
	firstPermit, err := suite.database.PermitRepo().Create(firstPlan)
	require.NoError(suite.T(), err)

	// second permit's dates start strictly after the first's end, for the same car
	secondPlan := storage.PermitCreationPlan{
		ExistingCarID: firstPermit.CarID,
		Permit: models.Permit{
			ResidentID:   models.TestResident.ID,
			LicensePlate: "txlp6",
			Color:        "color",
			Make:         "make",
			Model:        "model",
			StartDate:    startDate.Add(48 * time.Hour),
			EndDate:      startDate.Add(72 * time.Hour),
		},
		PermitLength: 1,
	}
	_, err = suite.database.PermitRepo().Create(secondPlan)
	require.NoError(suite.T(), err)
}

func (suite *permitRepoTestSuite) TestCreate_ResidentTwoActivePermits_ReturnsTooManyActivePermits() {
	startDate := time.Now()
	for i, lp := range []string{"txlp7", "txlp8"} {
		plan := storage.PermitCreationPlan{
			NewCar: &models.Car{ResidentID: models.TestResident.ID, LicensePlate: lp, Color: "color", Make: "make", Model: "model"},
			Permit: models.Permit{
				ResidentID:   models.TestResident.ID,
				LicensePlate: lp,
				Color:        "color",
				Make:         "make",
				Model:        "model",
				StartDate:    startDate,
				EndDate:      startDate.Add(24 * time.Hour),
			},
		}
		_, err := suite.database.PermitRepo().Create(plan)
		require.NoError(suite.T(), err, "filler permit %d failed", i)
	}

	thirdPlan := storage.PermitCreationPlan{
		NewCar: &models.Car{ResidentID: models.TestResident.ID, LicensePlate: "txlp9", Color: "color", Make: "make", Model: "model"},
		Permit: models.Permit{
			ResidentID:   models.TestResident.ID,
			LicensePlate: "txlp9",
			Color:        "color",
			Make:         "make",
			Model:        "model",
			StartDate:    startDate,
			EndDate:      startDate.Add(24 * time.Hour),
		},
	}
	_, err := suite.database.PermitRepo().Create(thirdPlan)
	require.ErrorIs(suite.T(), err, storage.ErrResidentTooManyActivePermits)
}

func (suite *permitRepoTestSuite) TestCreate_NonexistentResident_ReturnsReferenceNotFound() {
	startDate := time.Now()
	setupPlan := storage.PermitCreationPlan{
		NewCar: &models.Car{ResidentID: models.TestResident.ID, LicensePlate: "txlp11", Color: "color", Make: "make", Model: "model"},
		Permit: models.Permit{
			ResidentID:   models.TestResident.ID,
			LicensePlate: "txlp11",
			Color:        "color",
			Make:         "make",
			Model:        "model",
			StartDate:    startDate,
			EndDate:      startDate.Add(24 * time.Hour),
		},
		PermitLength: 1,
	}
	existingPermit, err := suite.database.PermitRepo().Create(setupPlan)
	require.NoError(suite.T(), err)

	plan := storage.PermitCreationPlan{
		ExistingCarID: existingPermit.CarID,
		Permit: models.Permit{
			ResidentID:   "ZZZZZZZZ",
			LicensePlate: "txlp11",
			Color:        "color",
			Make:         "make",
			Model:        "model",
			StartDate:    startDate.Add(48 * time.Hour),
			EndDate:      startDate.Add(72 * time.Hour),
		},
		PermitLength: 1,
	}
	_, err = suite.database.PermitRepo().Create(plan)
	require.ErrorIs(suite.T(), err, storage.ErrReferenceNotFound)
}

func (suite *permitRepoTestSuite) TestDelete_SubtractsResidentAndCarDaysAndRemovesPermit() {
	startDate := time.Now()
	plan := storage.PermitCreationPlan{
		NewCar: &models.Car{ResidentID: models.TestResident.ID, LicensePlate: "txlp3", Color: "color", Make: "make", Model: "model"},
		Permit: models.Permit{
			ResidentID:   models.TestResident.ID,
			LicensePlate: "txlp3",
			Color:        "color",
			Make:         "make",
			Model:        "model",
			StartDate:    startDate,
			EndDate:      startDate.Add(72 * time.Hour),
			AffectsDays:  true,
		},
		PermitLength: 3,
	}

	createdPermit, err := suite.database.PermitRepo().Create(plan)
	require.NoError(suite.T(), err)

	residentBefore, err := suite.database.ResidentRepo().GetOne(models.TestResident.ID)
	require.NoError(suite.T(), err)
	carBefore, err := suite.database.CarRepo().GetOne(createdPermit.CarID)
	require.NoError(suite.T(), err)

	require.NoError(suite.T(), suite.database.PermitRepo().Delete(createdPermit.ID))

	_, err = suite.database.PermitRepo().GetOne(createdPermit.ID)
	require.ErrorIs(suite.T(), err, storage.ErrNotFound)

	residentAfter, err := suite.database.ResidentRepo().GetOne(models.TestResident.ID)
	require.NoError(suite.T(), err)
	require.Equal(suite.T(), *residentBefore.AmtParkingDaysUsed-3, *residentAfter.AmtParkingDaysUsed)

	carAfter, err := suite.database.CarRepo().GetOne(createdPermit.CarID)
	require.NoError(suite.T(), err)
	require.Equal(suite.T(), *carBefore.AmtParkingDaysUsed-3, *carAfter.AmtParkingDaysUsed)
}

func (suite *permitRepoTestSuite) TestDelete_SucceedsWhenCarAlreadyDeleted() {
	startDate := time.Now()
	plan := storage.PermitCreationPlan{
		NewCar: &models.Car{ResidentID: models.TestResident.ID, LicensePlate: "txlp4", Color: "color", Make: "make", Model: "model"},
		Permit: models.Permit{
			ResidentID:   models.TestResident.ID,
			LicensePlate: "txlp4",
			Color:        "color",
			Make:         "make",
			Model:        "model",
			StartDate:    startDate,
			EndDate:      startDate.Add(24 * time.Hour),
			AffectsDays:  true,
		},
		PermitLength: 1,
	}

	createdPermit, err := suite.database.PermitRepo().Create(plan)
	require.NoError(suite.T(), err)

	residentBefore, err := suite.database.ResidentRepo().GetOne(models.TestResident.ID)
	require.NoError(suite.T(), err)

	require.NoError(suite.T(), suite.database.CarRepo().Delete(createdPermit.CarID))

	require.NoError(suite.T(), suite.database.PermitRepo().Delete(createdPermit.ID))

	_, err = suite.database.PermitRepo().GetOne(createdPermit.ID)
	require.ErrorIs(suite.T(), err, storage.ErrNotFound)

	residentAfter, err := suite.database.ResidentRepo().GetOne(models.TestResident.ID)
	require.NoError(suite.T(), err)
	require.Equal(suite.T(), *residentBefore.AmtParkingDaysUsed-1, *residentAfter.AmtParkingDaysUsed)
}

func (suite *permitRepoTestSuite) TestDelete_NonexistentPermit_ReturnsNotFound() {
	err := suite.database.PermitRepo().Delete(999999)
	require.ErrorIs(suite.T(), err, storage.ErrNotFound)
}
