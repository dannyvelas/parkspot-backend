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

	for i, lp := range []string{"txlp1filla", "txlp1fillb"} {
		fillerPlan := storage.PermitCreationPlan{
			AssociatedCar: storage.CarToCreate{LicensePlate: lp, Color: "color", Make: "make", Model: "model"},
			ResidentID:    models.TestResident.ID,
			StartDate:     startDate,
			EndDate:       startDate.Add(24 * time.Hour),
			PermitLength:  1,
		}
		_, err := suite.database.PermitRepo().Create(fillerPlan)
		require.NoError(suite.T(), err, "filler permit %d failed", i)
	}

	plan := storage.PermitCreationPlan{
		AssociatedCar: storage.CarToCreate{LicensePlate: "txlp1", Color: "color", Make: "make", Model: "model"},
		ResidentID:    models.TestResident.ID,
		StartDate:     startDate,
		EndDate:       startDate.Add(24 * time.Hour),
		PermitLength:  1,
	}

	_, err := suite.database.PermitRepo().Create(plan)
	require.ErrorIs(suite.T(), err, storage.ErrResidentTooManyActivePermits)

	cars, err := suite.database.CarRepo().SelectWhere(models.CarFilter{LicensePlate: util.ToPtr("txlp1")}, storage.Page{})
	require.NoError(suite.T(), err)
	require.Empty(suite.T(), cars, "a car inserted inside a transaction whose later permit insert fails should be rolled back")
}

func (suite *permitRepoTestSuite) TestCreate_CommitsOnSuccess() {
	startDate := time.Now()
	plan := storage.PermitCreationPlan{
		AssociatedCar: storage.CarToCreate{LicensePlate: "txlp2", Color: "color", Make: "make", Model: "model"},
		ResidentID:    models.TestResident.ID,
		StartDate:     startDate,
		EndDate:       startDate.Add(24 * time.Hour),
		PermitLength:  1,
	}

	_, err := suite.database.PermitRepo().Create(plan)
	require.NoError(suite.T(), err)

	cars, err := suite.database.CarRepo().SelectWhere(models.CarFilter{LicensePlate: util.ToPtr("txlp2")}, storage.Page{})
	require.NoError(suite.T(), err)
	require.Len(suite.T(), cars, 1)
}

func (suite *permitRepoTestSuite) TestCreate_ExistingCar_SnapshotsCarsCurrentFieldsItself() {
	startDate := time.Now()
	setupPlan := storage.PermitCreationPlan{
		AssociatedCar: storage.CarToCreate{LicensePlate: "txlp5", Color: "color", Make: "make", Model: "model"},
		ResidentID:    models.TestResident.ID,
		StartDate:     startDate,
		EndDate:       startDate.Add(24 * time.Hour),
		PermitLength:  1,
	}
	_, err := suite.database.PermitRepo().Create(setupPlan)
	require.NoError(suite.T(), err)

	car, err := suite.database.CarRepo().GetOneByLicensePlate(models.TestResident.ID, "txlp5")
	require.NoError(suite.T(), err)

	plan := storage.PermitCreationPlan{
		AssociatedCar: storage.ExistingCar{CarID: car.ID},
		ResidentID:    models.TestResident.ID,
		StartDate:     startDate.Add(48 * time.Hour),
		EndDate:       startDate.Add(72 * time.Hour),
		PermitLength:  1,
	}
	createdPermit, err := suite.database.PermitRepo().Create(plan)
	require.NoError(suite.T(), err)

	require.Equal(suite.T(), car.LicensePlate, createdPermit.LicensePlate)
	require.Equal(suite.T(), car.Color, createdPermit.Color)
	require.Equal(suite.T(), car.Make, createdPermit.Make)
	require.Equal(suite.T(), car.Model, createdPermit.Model)
}

func (suite *permitRepoTestSuite) TestCreate_NonOverlappingCarDates_Positive() {
	startDate := time.Now()
	firstPlan := storage.PermitCreationPlan{
		AssociatedCar: storage.CarToCreate{LicensePlate: "txlp6", Color: "color", Make: "make", Model: "model"},
		ResidentID:    models.TestResident.ID,
		StartDate:     startDate,
		EndDate:       startDate.Add(24 * time.Hour),
		PermitLength:  1,
	}
	_, err := suite.database.PermitRepo().Create(firstPlan)
	require.NoError(suite.T(), err)

	car, err := suite.database.CarRepo().GetOneByLicensePlate(models.TestResident.ID, "txlp6")
	require.NoError(suite.T(), err)

	// second permit's dates start strictly after the first's end, for the same car
	secondPlan := storage.PermitCreationPlan{
		AssociatedCar: storage.ExistingCar{CarID: car.ID},
		ResidentID:    models.TestResident.ID,
		StartDate:     startDate.Add(48 * time.Hour),
		EndDate:       startDate.Add(72 * time.Hour),
		PermitLength:  1,
	}
	_, err = suite.database.PermitRepo().Create(secondPlan)
	require.NoError(suite.T(), err)
}

func (suite *permitRepoTestSuite) TestCreate_ResidentTwoActivePermits_ReturnsTooManyActivePermits() {
	startDate := time.Now()
	for i, lp := range []string{"txlp7", "txlp8"} {
		plan := storage.PermitCreationPlan{
			AssociatedCar: storage.CarToCreate{LicensePlate: lp, Color: "color", Make: "make", Model: "model"},
			ResidentID:    models.TestResident.ID,
			StartDate:     startDate,
			EndDate:       startDate.Add(24 * time.Hour),
		}
		_, err := suite.database.PermitRepo().Create(plan)
		require.NoError(suite.T(), err, "filler permit %d failed", i)
	}

	thirdPlan := storage.PermitCreationPlan{
		AssociatedCar: storage.CarToCreate{LicensePlate: "txlp9", Color: "color", Make: "make", Model: "model"},
		ResidentID:    models.TestResident.ID,
		StartDate:     startDate,
		EndDate:       startDate.Add(24 * time.Hour),
	}
	_, err := suite.database.PermitRepo().Create(thirdPlan)
	require.ErrorIs(suite.T(), err, storage.ErrResidentTooManyActivePermits)
}

func (suite *permitRepoTestSuite) TestCreate_NonexistentResident_ReturnsReferenceNotFound() {
	startDate := time.Now()
	setupPlan := storage.PermitCreationPlan{
		AssociatedCar: storage.CarToCreate{LicensePlate: "txlp11", Color: "color", Make: "make", Model: "model"},
		ResidentID:    models.TestResident.ID,
		StartDate:     startDate,
		EndDate:       startDate.Add(24 * time.Hour),
		PermitLength:  1,
	}
	_, err := suite.database.PermitRepo().Create(setupPlan)
	require.NoError(suite.T(), err)

	car, err := suite.database.CarRepo().GetOneByLicensePlate(models.TestResident.ID, "txlp11")
	require.NoError(suite.T(), err)

	plan := storage.PermitCreationPlan{
		AssociatedCar: storage.ExistingCar{CarID: car.ID},
		ResidentID:    "ZZZZZZZZ",
		StartDate:     startDate.Add(48 * time.Hour),
		EndDate:       startDate.Add(72 * time.Hour),
		PermitLength:  1,
	}
	_, err = suite.database.PermitRepo().Create(plan)
	require.ErrorIs(suite.T(), err, storage.ErrReferenceNotFound)
}

func (suite *permitRepoTestSuite) TestDelete_SubtractsResidentDaysAndRemovesPermit() {
	startDate := time.Now()
	plan := storage.PermitCreationPlan{
		AssociatedCar: storage.CarToCreate{LicensePlate: "txlp3", Color: "color", Make: "make", Model: "model"},
		ResidentID:    models.TestResident.ID,
		StartDate:     startDate,
		EndDate:       startDate.Add(72 * time.Hour),
		PermitLength:  3,
	}

	createdPermit, err := suite.database.PermitRepo().Create(plan)
	require.NoError(suite.T(), err)

	residentBefore, err := suite.database.ResidentRepo().GetOne(models.TestResident.ID)
	require.NoError(suite.T(), err)

	require.NoError(suite.T(), suite.database.PermitRepo().Delete(createdPermit.ID))

	_, err = suite.database.PermitRepo().GetOne(createdPermit.ID)
	require.ErrorIs(suite.T(), err, storage.ErrNotFound)

	residentAfter, err := suite.database.ResidentRepo().GetOne(models.TestResident.ID)
	require.NoError(suite.T(), err)
	require.Equal(suite.T(), *residentBefore.AmtParkingDaysUsed-3, *residentAfter.AmtParkingDaysUsed)
}

func (suite *permitRepoTestSuite) TestDelete_SucceedsWhenCarAlreadyDeleted() {
	startDate := time.Now()
	plan := storage.PermitCreationPlan{
		AssociatedCar: storage.CarToCreate{LicensePlate: "txlp4", Color: "color", Make: "make", Model: "model"},
		ResidentID:    models.TestResident.ID,
		StartDate:     startDate,
		EndDate:       startDate.Add(24 * time.Hour),
		PermitLength:  1,
	}

	createdPermit, err := suite.database.PermitRepo().Create(plan)
	require.NoError(suite.T(), err)

	residentBefore, err := suite.database.ResidentRepo().GetOne(models.TestResident.ID)
	require.NoError(suite.T(), err)

	createdCar, err := suite.database.CarRepo().GetOneByLicensePlate(models.TestResident.ID, "txlp4")
	require.NoError(suite.T(), err)
	require.NoError(suite.T(), suite.database.CarRepo().Delete(createdCar.ID))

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
