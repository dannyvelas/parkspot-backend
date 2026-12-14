package app

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/dannyvelas/parkspot-backend/config"
	"github.com/dannyvelas/parkspot-backend/models"
	"github.com/dannyvelas/parkspot-backend/storage/psql"
	"github.com/golang-jwt/jwt/v4"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
	"github.com/testcontainers/testcontainers-go"
	"golang.org/x/crypto/bcrypt"
)

type authTestSuite struct {
	suite.Suite
	container       testcontainers.Container
	database        psql.Database
	jwtService      JWTService
	authService     AuthService
	residentService ResidentService // kept here so we can tear down between tests
	adminService    AdminService    // kept here so we can tear down between tests
}

func TestAuthService(t *testing.T) {
	suite.Run(t, new(authTestSuite))
}

func (suite *authTestSuite) SetupSuite() {
	// configure and start container
	container, database, err := psql.NewSandboxDatabase()
	if err != nil {
		suite.T().Fatalf("error getting sandbox database: %v", err)
	}
	// save container in suite struct so we can terminate it on suite teardown
	suite.container = container
	suite.database = database

	// create services that are needed to create services used in this suite
	suite.jwtService = NewJWTService(config.TokenConfig{AccessSecret: "accessSecret", RefreshSecret: "refreshSecret", ResetSecret: "resetSecret"})
	suite.adminService = NewAdminService(database.AdminRepo())

	// create services used in this test suite
	suite.residentService = NewResidentService(database.ResidentRepo())
	mailerService, err := NewMailerService("", config.OAuthConfig{})
	if err != nil {
		suite.T().Fatalf("error creating mailer service: %v", err)
	}
	suite.authService = NewAuthService(suite.jwtService, suite.adminService, suite.residentService, mailerService)
}

func (suite *authTestSuite) SetupTest() {
	// create resident
	if _, err := suite.residentService.Create(testActor, models.TestResident); err != nil {
		suite.T().Fatalf("failed to create resident: %v", err)
	}

	// create admin
	if _, err := suite.adminService.Create(models.TestAdmin); err != nil {
		suite.T().Fatalf("failed to create admin: %v", err)
	}
}

func (suite *authTestSuite) TearDownSuite() {
	err := suite.container.Terminate(context.Background())
	if err != nil {
		require.NoError(suite.T(), fmt.Errorf("error tearing down container: %v", err))
	}
}

func (suite *authTestSuite) TearDownTest() {
	if err := suite.database.ResetTables("resident", "admin"); err != nil {
		suite.T().Fatalf("encountered error resetting auth repo in-between tests: %v", err)
	}
}

func (suite *authTestSuite) Test_setPassword() {
	const desiredPassword = "newPass"
	if err := suite.authService.setPassword(models.TestResident.ID, desiredPassword); err != nil {
		require.NoError(suite.T(), fmt.Errorf("error resetting password: %v", err))
	}

	resident, err := suite.residentService.GetOne(testActor, models.TestResident.ID)
	if err != nil {
		require.NoError(suite.T(), fmt.Errorf("error getting resident from database: %v", err))
	}

	if err := bcrypt.CompareHashAndPassword(
		[]byte(resident.Password),
		[]byte(desiredPassword),
	); err != nil {
		require.NoError(suite.T(), fmt.Errorf("expected passwords to be the same but they werent: %v", err))
	}
}

func (suite *authTestSuite) Test_setPassword_Admin() {
	const desiredPassword = "newPass"
	if err := suite.authService.setPassword(models.TestAdmin.ID, desiredPassword); err != nil {
		require.NoError(suite.T(), fmt.Errorf("error resetting password: %v", err))
	}

	admin, err := suite.adminService.GetOne(models.TestAdmin.ID)
	if err != nil {
		require.NoError(suite.T(), fmt.Errorf("error getting admin from database: %v", err))
	}

	if err := bcrypt.CompareHashAndPassword(
		[]byte(admin.Password),
		[]byte(desiredPassword),
	); err != nil {
		require.NoError(suite.T(), fmt.Errorf("expected passwords to be the same but they werent: %v", err))
	}
}

func (suite *authTestSuite) TestChangePassword_CorrectOldPassword_Positive() {
	const desiredPassword = "newPass"
	err := suite.authService.ChangePassword(models.TestResident.ID, models.TestResident.Password, desiredPassword)
	require.NoError(suite.T(), err)

	resident, err := suite.residentService.GetOne(testActor, models.TestResident.ID)
	require.NoError(suite.T(), err)

	err = bcrypt.CompareHashAndPassword([]byte(resident.Password), []byte(desiredPassword))
	require.NoError(suite.T(), err)

	require.Equal(suite.T(), *models.TestResident.TokenVersion+1, *resident.TokenVersion,
		"token version should have been bumped, invalidating other sessions")
}

func (suite *authTestSuite) TestChangePassword_WrongOldPassword_Negative() {
	err := suite.authService.ChangePassword(models.TestResident.ID, "wrongOldPassword", "newPass")
	require.Error(suite.T(), err)

	var unauthorized Unauthorized
	require.ErrorAs(suite.T(), err, &unauthorized)
	require.Equal(suite.T(), "old password is incorrect", unauthorized.Message)

	resident, err := suite.residentService.GetOne(testActor, models.TestResident.ID)
	require.NoError(suite.T(), err)

	err = bcrypt.CompareHashAndPassword([]byte(resident.Password), []byte(models.TestResident.Password))
	require.NoError(suite.T(), err, "password should not have changed")

	require.Equal(suite.T(), *models.TestResident.TokenVersion, *resident.TokenVersion,
		"token version should not have changed")
}

func (suite *authTestSuite) TestResetPassword_ValidToken_Positive() {
	const desiredPassword = "newPass"
	token, err := suite.jwtService.NewResetPasswordToken(models.TestResident.ID)
	require.NoError(suite.T(), err)

	err = suite.authService.ResetPassword(token, desiredPassword)
	require.NoError(suite.T(), err)

	resident, err := suite.residentService.GetOne(testActor, models.TestResident.ID)
	require.NoError(suite.T(), err)

	err = bcrypt.CompareHashAndPassword([]byte(resident.Password), []byte(desiredPassword))
	require.NoError(suite.T(), err)

	require.Equal(suite.T(), *models.TestResident.TokenVersion+1, *resident.TokenVersion,
		"token version should have been bumped, invalidating other sessions")
}

func (suite *authTestSuite) TestResetPassword_InvalidToken_Negative() {
	err := suite.authService.ResetPassword("garbage", "newPass")
	require.Error(suite.T(), err)

	var unauthorized Unauthorized
	require.ErrorAs(suite.T(), err, &unauthorized)
	require.Equal(suite.T(), "", unauthorized.Message)

	resident, err := suite.residentService.GetOne(testActor, models.TestResident.ID)
	require.NoError(suite.T(), err)

	err = bcrypt.CompareHashAndPassword([]byte(resident.Password), []byte(models.TestResident.Password))
	require.NoError(suite.T(), err, "password should not have changed")

	require.Equal(suite.T(), *models.TestResident.TokenVersion, *resident.TokenVersion,
		"token version should not have changed")
}

func (suite *authTestSuite) TestResetPassword_ExpiredToken_Negative() {
	claims := resetPasswordClaims{
		ID:               models.TestResident.ID,
		RegisteredClaims: jwt.RegisteredClaims{ExpiresAt: jwt.NewNumericDate(time.Now().Add(-time.Minute))},
	}
	expiredToken, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(suite.jwtService.resetSecret)
	require.NoError(suite.T(), err)

	err = suite.authService.ResetPassword(expiredToken, "newPass")
	require.Error(suite.T(), err)

	var unauthorized Unauthorized
	require.ErrorAs(suite.T(), err, &unauthorized)
	require.Equal(suite.T(), "", unauthorized.Message)
}
