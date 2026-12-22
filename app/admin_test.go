package app

import (
	"context"
	"fmt"
	"testing"

	"github.com/dannyvelas/parkspot-backend/models"
	"github.com/dannyvelas/parkspot-backend/storage/psql"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
	"github.com/testcontainers/testcontainers-go"
)

type adminTestSuite struct {
	suite.Suite
	container    testcontainers.Container
	database     psql.Database
	adminService AdminService
}

func TestAdminService(t *testing.T) {
	suite.Run(t, new(adminTestSuite))
}

func (suite *adminTestSuite) SetupSuite() {
	container, database, err := psql.NewSandboxDatabase()
	if err != nil {
		suite.T().Fatalf("error getting sandbox database: %v", err)
	}
	suite.container = container
	suite.database = database

	// service dependency
	suite.adminService = NewAdminService(database.AdminRepo())
}

func (suite *adminTestSuite) TearDownSuite() {
	if err := suite.container.Terminate(context.Background()); err != nil {
		require.NoError(suite.T(), fmt.Errorf("error tearing down container: %v", err))
	}
}

func (suite *adminTestSuite) TearDownTest() {
	if err := suite.database.ResetTables("admin"); err != nil {
		suite.T().Fatalf("encountered error resetting admin repo in-between tests: %v", err)
	}
}

func (suite *adminTestSuite) TestCreate_AdminDuplicateEmail_Negative() {
	admin1 := models.Admin{
		ID:        "B0000000",
		FirstName: "first",
		LastName:  "admin",
		Email:     "email@example.com",
		Password:  "password",
	}
	adminSameEmail := models.Admin{
		ID:        "B1111111",
		FirstName: "second",
		LastName:  "admin",
		Email:     "email@example.com",
		Password:  "password",
	}

	_, err := suite.adminService.Create(admin1)
	require.NoError(suite.T(), err, "error creating admin when setting up test")

	_, err = suite.adminService.Create(adminSameEmail)
	require.NotNil(suite.T(), err, "successfully created admin with duplicate email when it shouldn't have")

	var got AlreadyExists
	require.ErrorAs(suite.T(), err, &got, "unexpected error: %v", err)

	suite.Contains(got.Resource, "ID or email")
}

func (suite *adminTestSuite) TestUpdate_AllEditFieldsEmpty_Negative() {
	patch := models.AdminPatch{ID: "B0000000"}

	_, err := suite.adminService.Update(patch)
	require.NotNil(suite.T(), err, "successfully updated admin with all empty fields when it shouldn't have")

	var got AllEditFieldsEmpty
	require.ErrorAs(suite.T(), err, &got, "unexpected error: %v", err)
}

func (suite *adminTestSuite) TestCreate_AdminDuplicateID_Negative() {
	admin1 := models.Admin{
		ID:        "B0000000",
		FirstName: "first",
		LastName:  "admin",
		Email:     "email1@example.com",
		Password:  "password",
	}
	adminSameID := models.Admin{
		ID:        "B0000000",
		FirstName: "second",
		LastName:  "admin",
		Email:     "email2@example.com",
		Password:  "password",
	}

	_, err := suite.adminService.Create(admin1)
	require.NoError(suite.T(), err, "error creating admin when setting up test")

	_, err = suite.adminService.Create(adminSameID)
	require.NotNil(suite.T(), err, "successfully created admin with duplicate ID when it shouldn't have")

	var got AlreadyExists
	require.ErrorAs(suite.T(), err, &got, "unexpected error: %v", err)

	suite.Contains(got.Resource, "ID or email")
}
