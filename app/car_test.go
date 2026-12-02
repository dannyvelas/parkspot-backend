package app

import (
	"context"
	"fmt"
	"testing"

	"github.com/dannyvelas/parkspot-backend/models"
	"github.com/dannyvelas/parkspot-backend/storage/psql"
	"github.com/imdario/mergo"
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

	suite.carService = NewCarService(database.CarRepo(), database.ResidentRepo())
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
	carWithIDThatDNE := models.Car{ID: "9b6d89a6-0b66-4170-be8d-eba43f8bf478", LicensePlate: "NEWLP"}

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
		argument models.Car
		expected models.Car
	}
	tests := map[string]test{
		"licensePlate":              {argument: models.Car{ID: carToEdit.ID, LicensePlate: "NEWLP"}},
		"licensePlate, color":       {argument: models.Car{ID: carToEdit.ID, LicensePlate: "NEWLP", Color: "NEWCOLOR"}},
		"licensePlate, color, make": {argument: models.Car{ID: carToEdit.ID, LicensePlate: "NEWLP", Color: "NEWCOLOR", Make: "NEWMAKE"}},
		"model":                     {argument: models.Car{ID: carToEdit.ID, Model: "NEWMODEL"}},
		"licensePlateNoChange":      {argument: models.Car{ID: carToEdit.ID, LicensePlate: "lp1"}},
	}
	for testName, test_ := range tests {
		expected := test_.argument
		if err := mergo.Merge(&expected, carToEdit); err != nil {
			require.NoError(suite.T(), fmt.Errorf("error merging when preparing test: %v\n", err))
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

func (suite *carTestSuite) TestCreate_ResidentDNE_Negative() {
	carOfNonexistentResident := models.NewCar("", "B9999999", "lp1", "color", "make", "model", 0)
	_, err := suite.carService.Create(testActor, carOfNonexistentResident)
	require.ErrorIs(suite.T(), err, ResidentForCarDNE{}, "expected a nonexistent residentID to error out instead of failing in the database")
}
