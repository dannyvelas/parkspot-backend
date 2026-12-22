package app

import (
	"context"
	"fmt"
	"testing"

	"github.com/dannyvelas/parkspot-backend/models"
	"github.com/dannyvelas/parkspot-backend/storage/psql"
	"github.com/dannyvelas/parkspot-backend/util"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
	"github.com/testcontainers/testcontainers-go"
)

// testActor is used throughout this package's white-box tests to call
// authz-gated service methods without exercising authz itself: admin has
// unrestricted (Any) access to every resource, so it never gets in the way
// of a test that's really about business logic. See authz/authz.go.
var testActor = AccessPayload{Role: models.AdminRole}

type carTestSuite struct {
	suite.Suite
	container  testcontainers.Container
	database   psql.Database
	carService CarService
}

func TestCarService(t *testing.T) {
	suite.Run(t, new(carTestSuite))
}

func (suite *carTestSuite) SetupSuite() {
	// configure and start container
	container, database, err := psql.NewSandboxDatabase()
	if err != nil {
		suite.T().Fatalf("error getting sandbox database: %v", err)
	}
	// save container in suite struct so we can terminate it on suite teardown
	suite.container = container
	suite.database = database

	residentService := NewResidentService(database.ResidentRepo())
	// use default models.TestResident for duration of tests
	if _, err := residentService.Create(testActor, models.TestResident); err != nil {
		suite.TearDownSuite()
		suite.T().Fatalf("tearing down because failed to create resident: %v", err)
	}
	// a second resident, used by tests that need to prove behavior is scoped per-resident
	if _, err := residentService.Create(testActor, models.TestResidentUnlimDays); err != nil {
		suite.TearDownSuite()
		suite.T().Fatalf("tearing down because failed to create second resident: %v", err)
	}

	suite.carService = NewCarService(database.CarRepo())
}

func (suite *carTestSuite) TearDownSuite() {
	err := suite.container.Terminate(context.Background())
	if err != nil {
		require.NoError(suite.T(), fmt.Errorf("error tearing down container: %v", err))
	}
}

func (suite *carTestSuite) TearDownTest() {
	if err := suite.database.ResetTables("car"); err != nil {
		suite.T().Fatalf("encountered error resetting car repo in-between tests: %v", err)
	}
}

func (suite *carTestSuite) TestEdit_CarDNE_Negative() {
	carWithIDThatDNE := models.CarPatch{ID: "9b6d89a6-0b66-4170-be8d-eba43f8bf478", LicensePlate: util.ToPtr("NEWLP")}

	_, err := suite.carService.Update(testActor, carWithIDThatDNE)
	require.Error(suite.T(), err, "No error encountered when editing a non-existing car")

	var notFound NotFound
	require.ErrorAsf(suite.T(), err, &notFound, "Couldn't cast error to NotFound. Error is: %v", err)

	require.Equal(suite.T(), "car", notFound.Resource)
}

func (suite *carTestSuite) TestEdit_Car_Positive() {
	carToEdit := models.NewCar("d1e0affb-14e7-4e9f-b8a3-70be7d49d063", models.TestResident.ID, "lp1", "color", "make", "model", 0)

	// set up a table of tests
	type test struct {
		argument models.CarPatch
		expected models.Car
	}
	tests := map[string]test{
		"licensePlate":               {argument: models.CarPatch{ID: carToEdit.ID, LicensePlate: util.ToPtr("NEWLP")}},
		"licensePlate, color":        {argument: models.CarPatch{ID: carToEdit.ID, LicensePlate: util.ToPtr("NEWLP"), Color: util.ToPtr("NEWCOLOR")}},
		"licensePlate, color, make":  {argument: models.CarPatch{ID: carToEdit.ID, LicensePlate: util.ToPtr("NEWLP"), Color: util.ToPtr("NEWCOLOR"), Make: util.ToPtr("NEWMAKE")}},
		"model":                      {argument: models.CarPatch{ID: carToEdit.ID, Model: util.ToPtr("NEWMODEL")}},
		"licensePlateNoChange":       {argument: models.CarPatch{ID: carToEdit.ID, LicensePlate: util.ToPtr("lp1")}},
		"licensePlateClearedToEmpty": {argument: models.CarPatch{ID: carToEdit.ID, LicensePlate: util.ToPtr("")}},
	}
	for testName, test_ := range tests {
		expected := carToEdit
		if test_.argument.LicensePlate != nil {
			expected.LicensePlate = *test_.argument.LicensePlate
		}
		if test_.argument.Color != nil {
			expected.Color = *test_.argument.Color
		}
		if test_.argument.Make != nil {
			expected.Make = *test_.argument.Make
		}
		if test_.argument.Model != nil {
			expected.Model = *test_.argument.Model
		}
		tests[testName] = test{argument: test_.argument, expected: expected}
	}

	// this func will execute one row of above table
	executeTest := func(test test) error {
		result, err := suite.carService.Update(testActor, test.argument)
		if err != nil {
			return fmt.Errorf("error making request: %v", err)
		}

		suite.Equal(test.expected.ID, result.ID)
		suite.Equal(test.expected.LicensePlate, result.LicensePlate)
		suite.Equal(test.expected.Color, result.Color)
		suite.Equal(test.expected.Make, result.Make)
		suite.Equal(test.expected.Model, result.Model)

		return nil
	}

	for testName, test := range tests {
		createdCar, err := suite.carService.Create(testActor, carToEdit)
		require.NoError(suite.T(), err)

		err = executeTest(test)
		if err != nil {
			require.NoError(suite.T(), fmt.Errorf("%s failed: %v", testName, err))
		}

		err = suite.carService.Delete(testActor, createdCar.ID)
		if err != nil {
			require.NoError(suite.T(), err)
		}
	}
}

func (suite *carTestSuite) TestEdit_CarRepeatLP_Negative() {
	carA, err := suite.carService.Create(testActor, models.NewCar("", models.TestResident.ID, "lpA", "color", "make", "model", 0))
	require.NoError(suite.T(), err)

	carB, err := suite.carService.Create(testActor, models.NewCar("", models.TestResident.ID, "lpB", "color", "make", "model", 0))
	require.NoError(suite.T(), err)

	_, err = suite.carService.Update(testActor, models.CarPatch{ID: carB.ID, LicensePlate: util.ToPtr(carA.LicensePlate)})
	require.NotNil(suite.T(), err, "error when updating car to a duplicate LP was not nil but it should have been")

	var got AlreadyExists
	require.ErrorAs(suite.T(), err, &got, "error is expected to be one of already exists")
}

func (suite *carTestSuite) TestCreate_CarRepeatLP_Negative() {
	prevExistingCar := models.NewCar("", models.TestResident.ID, "lp1", "color", "make", "model", 0)
	if _, err := suite.carService.Create(testActor, prevExistingCar); err != nil {
		require.NoError(suite.T(), fmt.Errorf("error creating test car before running test: %v", err))
	}

	carWithSameLP := models.NewCar("", models.TestResident.ID, "lp1", "color", "make", "model", 0)
	_, err := suite.carService.Create(testActor, carWithSameLP)
	require.NotNil(suite.T(), err, "error when creating car with duplicate LP was not nil but it should have been")

	var got AlreadyExists
	require.ErrorAs(suite.T(), err, &got, "error is expected to be one of already exists")
}

func (suite *carTestSuite) TestCreate_CarRepeatLP_DifferentResident_Positive() {
	prevExistingCar := models.NewCar("", models.TestResident.ID, "lp1", "color", "make", "model", 0)
	if _, err := suite.carService.Create(testActor, prevExistingCar); err != nil {
		require.NoError(suite.T(), fmt.Errorf("error creating test car before running test: %v", err))
	}

	carWithSameLPDifferentResident := models.NewCar("", models.TestResidentUnlimDays.ID, "lp1", "color", "make", "model", 0)
	_, err := suite.carService.Create(testActor, carWithSameLPDifferentResident)
	require.NoError(suite.T(), err, "a different resident should be able to create a car with a licensePlate already used by another resident")
}

func (suite *carTestSuite) TestCreate_ResidentDNE_Negative() {
	carOfNonexistentResident := models.NewCar("", "B9999999", "lp1", "color", "make", "model", 0)
	_, err := suite.carService.Create(testActor, carOfNonexistentResident)
	require.ErrorIs(suite.T(), err, ResidentForCarDNE{}, "expected a nonexistent residentID to error out instead of failing in the database")
}

func (suite *carTestSuite) TestCreate_ExplicitIDWithOtherCarsPresent_Positive() {
	otherCar, err := suite.carService.Create(testActor, models.NewCar("", models.TestResident.ID, "otherlp", "color", "make", "model", 0))
	require.NoError(suite.T(), err)

	carWithExplicitID := models.NewCar("8f14e45f-ceea-467e-bd5d-69ddc8b1cf40", models.TestResident.ID, "explpid", "color", "make", "model", 0)
	created, err := suite.carService.Create(testActor, carWithExplicitID)
	require.NoError(suite.T(), err, "creating a car with an explicit, unused ID should succeed even when other cars already exist")
	require.Equal(suite.T(), carWithExplicitID.ID, created.ID)

	require.NoError(suite.T(), suite.carService.Delete(testActor, otherCar.ID))
	require.NoError(suite.T(), suite.carService.Delete(testActor, created.ID))
}
