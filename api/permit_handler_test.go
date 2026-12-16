package api

import (
	"context"
	"fmt"
	"net/http/httptest"
	"testing"

	"github.com/dannyvelas/parkspot-backend/app"
	"github.com/dannyvelas/parkspot-backend/config"
	"github.com/dannyvelas/parkspot-backend/models"
	"github.com/dannyvelas/parkspot-backend/storage/psql"
	"github.com/rs/zerolog/log"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
	"github.com/testcontainers/testcontainers-go"
)

type permitRouterSuite struct {
	suite.Suite
	container  testcontainers.Container
	testServer *httptest.Server
	app        app.App
}

func TestPermitRouter(t *testing.T) {
	suite.Run(t, new(permitRouterSuite))
}

func (suite *permitRouterSuite) SetupSuite() {
	c, err := config.NewConfig()
	if err != nil {
		log.Fatal().Msg(err.Error())
	}

	container, database, err := psql.NewSandboxDatabase()
	if err != nil {
		suite.T().Fatalf("error getting sandbox database: %v", err)
	}
	suite.container = container

	suite.app, err = app.NewApp(c, database)
	if err != nil {
		suite.T().Fatalf("error creating app: %v", err)
	}

	router := newRouter(c, suite.app)
	suite.testServer = httptest.NewServer(router)
}

func (suite *permitRouterSuite) TearDownSuite() {
	defer suite.testServer.Close()

	if err := suite.container.Terminate(context.Background()); err != nil {
		require.NoError(suite.T(), fmt.Errorf("error tearing down container: %v", err))
	}
}

func (suite *permitRouterSuite) TestAdmin_DeleteNonexistentPermit_Returns404() {
	token, err := suite.app.JWTService.NewAccess(models.TestAdmin.ID, models.AdminRole)
	if err != nil {
		require.NoError(suite.T(), fmt.Errorf("error creating access token for admin: %v", err))
	}

	endpoint := fmt.Sprintf("%s/api/permit/999999999", suite.testServer.URL)
	_, err = authenticatedReq[any, models.Permit]("DELETE", endpoint, token, nil)
	require.Error(suite.T(), err, "deleting a nonexistent permit should fail")

	require.ErrorContains(suite.T(), err, "404:", "deleting a nonexistent permit should respond 404, not the generic 500 an unexpected error gets")
}
