package app

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/dannyvelas/parkspot-backend/models"
	"github.com/dannyvelas/parkspot-backend/storage/psql"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
	"github.com/testcontainers/testcontainers-go"
)

type visitorTestSuite struct {
	suite.Suite
	container      testcontainers.Container
	database       psql.Database
	visitorService VisitorService
}

func TestVisitorService(t *testing.T) {
	suite.Run(t, new(visitorTestSuite))
}

func (suite *visitorTestSuite) SetupSuite() {
	container, database, err := psql.NewSandboxDatabase()
	if err != nil {
		suite.T().Fatalf("error getting sandbox database: %v", err)
	}
	suite.container = container
	suite.database = database

	residentService := NewResidentService(database.ResidentRepo())
	if _, err := residentService.Create(testActor, models.TestResident); err != nil {
		suite.TearDownSuite()
		suite.T().Fatalf("tearing down because failed to create resident: %v", err)
	}

	suite.visitorService = NewVisitorService(database.VisitorRepo())
}

func (suite *visitorTestSuite) TearDownSuite() {
	if err := suite.container.Terminate(context.Background()); err != nil {
		require.NoError(suite.T(), fmt.Errorf("error tearing down container: %v", err))
	}
}

func (suite *visitorTestSuite) TearDownTest() {
	if err := suite.database.ResetTables("visitor"); err != nil {
		suite.T().Fatalf("encountered error resetting visitor table in-between tests: %v", err)
	}
}

func (suite *visitorTestSuite) TestCreate_ResidentDNE_Negative() {
	nonexistentResidentActor := AccessPayload{ID: "B9999999", Role: models.ResidentRole}

	desiredVisitor := models.Visitor{
		FirstName:    "first",
		LastName:     "last",
		Relationship: "fam/fri",
		AccessStart:  time.Now(),
	}

	_, err := suite.visitorService.Create(nonexistentResidentActor, desiredVisitor)
	require.ErrorIs(suite.T(), err, ResidentForVisitorDNE{}, "expected a nonexistent residentID to error out instead of failing in the database")
}

func (suite *visitorTestSuite) TestCreate_GetOne_Delete_Positive() {
	residentActor := AccessPayload{ID: models.TestResident.ID, Role: models.ResidentRole}

	desiredVisitor := models.Visitor{
		FirstName:    "first",
		LastName:     "last",
		Relationship: "fam/fri",
		AccessStart:  time.Now(),
	}

	createdVisitor, err := suite.visitorService.Create(residentActor, desiredVisitor)
	require.NoError(suite.T(), err)
	require.Equal(suite.T(), models.TestResident.ID, createdVisitor.ResidentID)
	require.NotEmpty(suite.T(), createdVisitor.ID)

	fetched, err := suite.visitorService.getOne(createdVisitor.ID)
	require.NoError(suite.T(), err)
	require.Equal(suite.T(), createdVisitor.ID, fetched.ID)

	require.NoError(suite.T(), suite.visitorService.Delete(residentActor, createdVisitor.ID))

	var notFound NotFound
	_, err = suite.visitorService.getOne(createdVisitor.ID)
	require.ErrorAs(suite.T(), err, &notFound)
}
