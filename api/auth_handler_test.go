package api

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/dannyvelas/parkspot-backend/app"
	"github.com/dannyvelas/parkspot-backend/config"
	"github.com/dannyvelas/parkspot-backend/models"
	"github.com/dannyvelas/parkspot-backend/storage/psql"
	"github.com/dannyvelas/parkspot-backend/util"
	"github.com/google/go-cmp/cmp"
	"github.com/rs/zerolog/log"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
	"github.com/testcontainers/testcontainers-go"
)

type authRouterSuite struct {
	suite.Suite
	container  testcontainers.Container
	testServer *httptest.Server
	app        app.App
}

func TestAuthRouter(t *testing.T) {
	suite.Run(t, new(authRouterSuite))
}

func (suite *authRouterSuite) SetupSuite() {
	c, err := config.NewConfig()
	if err != nil {
		log.Fatal().Msg(err.Error())
	}

	// configure and start container
	container, database, err := psql.NewSandboxDatabase()
	if err != nil {
		suite.T().Fatalf("error getting sandbox database: %v", err)
	}
	// save container in suite struct so we can terminate it on suite teardown
	suite.container = container

	suite.app, err = app.NewApp(c, database)
	if err != nil {
		suite.T().Fatalf("error creating app: %v", err)
	}

	router := newRouter(c, suite.app)
	suite.testServer = httptest.NewServer(router)

	if _, err := suite.app.AdminService.Create(models.TestAdmin); err != nil {
		log.Fatal().Msgf("error creating test admin: %v", err.Error())
	}

	if _, err := suite.app.ResidentService.Create(adminActor, models.TestResident); err != nil {
		log.Fatal().Msgf("error creating test resident: %v", err.Error())
	}
}

func (suite *authRouterSuite) TearDownSuite() {
	defer suite.testServer.Close()

	if err := suite.container.Terminate(context.Background()); err != nil {
		require.NoError(suite.T(), fmt.Errorf("error tearing down container: %v", err))
	}
}

func (suite *authRouterSuite) TestLogin_Admin_Positive() {
	requestBody := fmt.Appendf(nil, `{
    "id":"%s",
    "password":"%s"
  }`,
		models.TestAdmin.ID,
		models.TestAdmin.Password)
	request, err := http.NewRequest("POST", suite.testServer.URL+"/api/login", bytes.NewBuffer(requestBody))
	if err != nil {
		suite.NoError(err)
		return
	}

	response, err := http.DefaultClient.Do(request)
	if err != nil {
		suite.NoError(err)
		return
	}
	defer func() { _ = response.Body.Close() }()

	if response.StatusCode != http.StatusOK {
		bodyBytes, err := io.ReadAll(response.Body)
		if err != nil {
			suite.NoError(err)
			return
		}
		suite.Empty(string(bodyBytes))
		return
	}

	var session app.Session
	if err := json.NewDecoder(response.Body).Decode(&session); err != nil {
		suite.NoError(err)
		return
	}

	expectedUser := models.TestAdmin.AsUser()
	suite.Empty(cmp.Diff(expectedUser, session.User), "user in response did not equal expected user")

	err = checkAccessToken(suite.app.JWTService, session.AccessToken, expectedUser)
	suite.NoError(err)

	err = checkRefreshToken(suite.app.JWTService, response.Cookies(), expectedUser.ID, expectedUser.TokenVersion)
	suite.NoError(err)
}

func (suite *authRouterSuite) TestLogin_Resident_Positive() {
	requestBody := fmt.Appendf(nil, `{
    "id":"%s",
    "password":"%s"
  }`, models.TestResident.ID, models.TestResident.Password)
	request, err := http.NewRequest("POST", suite.testServer.URL+"/api/login", bytes.NewBuffer(requestBody))
	if err != nil {
		suite.NoError(err)
		return
	}

	response, err := http.DefaultClient.Do(request)
	if err != nil {
		suite.NoError(err)
		return
	}
	defer func() { _ = response.Body.Close() }()

	if response.StatusCode != http.StatusOK {
		bodyBytes, err := io.ReadAll(response.Body)
		if err != nil {
			suite.NoError(err)
			return
		}
		suite.Empty(string(bodyBytes))
		return
	}

	var session app.Session
	if err := json.NewDecoder(response.Body).Decode(&session); err != nil {
		suite.NoError(err)
		return
	}

	expectedUser := models.TestResident.AsUser()
	suite.Empty(cmp.Diff(expectedUser, session.User), "user in response did not equal expected user")

	err = checkAccessToken(suite.app.JWTService, session.AccessToken, expectedUser)
	suite.NoError(err)

	err = checkRefreshToken(suite.app.JWTService, response.Cookies(), expectedUser.ID, expectedUser.TokenVersion)
	suite.NoError(err)
}

func (suite *authRouterSuite) TestRefreshTokens_Positive() {
	request, err := http.NewRequest("POST", suite.testServer.URL+"/api/refresh-tokens", bytes.NewBuffer([]byte{}))
	if err != nil {
		suite.NoError(fmt.Errorf("error creating http.Request: %s", err))
		return
	}

	expectedUser := models.TestResident.AsUser()
	refreshToken, err := suite.app.JWTService.NewRefresh(expectedUser.ID, expectedUser.TokenVersion)
	if err != nil {
		suite.NoError(fmt.Errorf("error creating refresh token: %s", err))
		return
	}
	cookie := http.Cookie{Name: config.RefreshCookieKey, Value: refreshToken, HttpOnly: true, Path: "/"}
	request.AddCookie(&cookie)

	response, err := http.DefaultClient.Do(request)
	if err != nil {
		suite.NoError(fmt.Errorf("error sending http.Request: %s", err))
		return
	}

	if response.StatusCode != http.StatusOK {
		bodyBytes, err := io.ReadAll(response.Body)
		if err != nil {
			suite.NoError(err)
			return
		}
		suite.Empty("Unexpected bad response: " + string(bodyBytes))
		return
	}

	var session app.Session
	if err := json.NewDecoder(response.Body).Decode(&session); err != nil {
		suite.NoError(err)
		return
	}

	suite.Empty(cmp.Diff(expectedUser, session.User), "user in response did not equal expected user")

	err = checkAccessToken(suite.app.JWTService, session.AccessToken, expectedUser)
	suite.NoError(err)

	err = checkRefreshToken(suite.app.JWTService, response.Cookies(), expectedUser.ID, expectedUser.TokenVersion)
	suite.NoError(err)
}

func (suite *authRouterSuite) login(id, password string) (app.Session, error) {
	requestBody := fmt.Appendf(nil, `{"id":"%s","password":"%s"}`, id, password)
	request, err := http.NewRequest("POST", suite.testServer.URL+"/api/login", bytes.NewBuffer(requestBody))
	if err != nil {
		return app.Session{}, err
	}

	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return app.Session{}, err
	}
	defer func() { _ = response.Body.Close() }()

	if response.StatusCode != http.StatusOK {
		return app.Session{}, fmt.Errorf("login returned unexpected status: %d", response.StatusCode)
	}

	var session app.Session
	if err := json.NewDecoder(response.Body).Decode(&session); err != nil {
		return app.Session{}, err
	}

	return session, nil
}

func (suite *authRouterSuite) TestChangePassword_Positive() {
	resident := models.Resident{
		ID:                 "B9999999",
		FirstName:          "Change",
		LastName:           "Password",
		Phone:              "1234567890",
		Email:              "change-password-positive@example.com",
		Password:           "oldPassABC",
		UnlimDays:          util.ToPtr(false),
		AmtParkingDaysUsed: util.ToPtr(0),
	}
	_, err := suite.app.ResidentService.Create(adminActor, resident)
	suite.Require().NoError(err)

	session, err := suite.login(resident.ID, resident.Password)
	suite.Require().NoError(err)

	requestBody := []byte(`{"oldPassword":"oldPassABC","newPassword":"newPassXYZ"}`)
	request, err := http.NewRequest("PUT", suite.testServer.URL+"/api/user/password", bytes.NewBuffer(requestBody))
	suite.Require().NoError(err)
	request.Header.Set("Authorization", "Bearer "+session.AccessToken)

	response, err := http.DefaultClient.Do(request)
	suite.Require().NoError(err)
	defer func() { _ = response.Body.Close() }()
	suite.Equal(http.StatusOK, response.StatusCode)

	_, err = suite.login(resident.ID, "newPassXYZ")
	suite.NoError(err, "should be able to login with new password")

	_, err = suite.login(resident.ID, resident.Password)
	suite.Error(err, "should not be able to login with old password anymore")
}

func (suite *authRouterSuite) TestChangePassword_RevokesOldRefreshTokens() {
	resident := models.Resident{
		ID:                 "B9999996",
		FirstName:          "Change",
		LastName:           "Password",
		Phone:              "1234567890",
		Email:              "change-password-revokes-refresh@example.com",
		Password:           "oldPassJKL",
		UnlimDays:          util.ToPtr(false),
		AmtParkingDaysUsed: util.ToPtr(0),
	}
	_, err := suite.app.ResidentService.Create(adminActor, resident)
	suite.Require().NoError(err)

	loginRequestBody := fmt.Appendf(nil, `{"id":"%s","password":"%s"}`, resident.ID, resident.Password)
	loginRequest, err := http.NewRequest("POST", suite.testServer.URL+"/api/login", bytes.NewBuffer(loginRequestBody))
	suite.Require().NoError(err)

	loginResponse, err := http.DefaultClient.Do(loginRequest)
	suite.Require().NoError(err)
	defer func() { _ = loginResponse.Body.Close() }()
	suite.Require().Equal(http.StatusOK, loginResponse.StatusCode)

	var session app.Session
	suite.Require().NoError(json.NewDecoder(loginResponse.Body).Decode(&session))

	cookieIndex := util.Find(loginResponse.Cookies(), func(cookie *http.Cookie) bool {
		return cookie.Name == config.RefreshCookieKey
	})
	suite.Require().NotEqual(-1, cookieIndex, "expected a refresh token cookie from login")
	oldRefreshCookie := loginResponse.Cookies()[cookieIndex]

	changeRequestBody := []byte(`{"oldPassword":"oldPassJKL","newPassword":"newPassMNO"}`)
	changeRequest, err := http.NewRequest("PUT", suite.testServer.URL+"/api/user/password", bytes.NewBuffer(changeRequestBody))
	suite.Require().NoError(err)
	changeRequest.Header.Set("Authorization", "Bearer "+session.AccessToken)

	changeResponse, err := http.DefaultClient.Do(changeRequest)
	suite.Require().NoError(err)
	defer func() { _ = changeResponse.Body.Close() }()
	suite.Require().Equal(http.StatusOK, changeResponse.StatusCode)

	refreshRequest, err := http.NewRequest("POST", suite.testServer.URL+"/api/refresh-tokens", bytes.NewBuffer([]byte{}))
	suite.Require().NoError(err)
	refreshRequest.AddCookie(oldRefreshCookie)

	refreshResponse, err := http.DefaultClient.Do(refreshRequest)
	suite.Require().NoError(err)
	defer func() { _ = refreshResponse.Body.Close() }()
	suite.Equal(http.StatusUnauthorized, refreshResponse.StatusCode,
		"a refresh token issued before the password change should be rejected afterward")

	secondLoginRequestBody := fmt.Appendf(nil, `{"id":"%s","password":"newPassMNO"}`, resident.ID)
	secondLoginRequest, err := http.NewRequest("POST", suite.testServer.URL+"/api/login", bytes.NewBuffer(secondLoginRequestBody))
	suite.Require().NoError(err)

	secondLoginResponse, err := http.DefaultClient.Do(secondLoginRequest)
	suite.Require().NoError(err)
	defer func() { _ = secondLoginResponse.Body.Close() }()
	suite.Require().Equal(http.StatusOK, secondLoginResponse.StatusCode)

	newCookieIndex := util.Find(secondLoginResponse.Cookies(), func(cookie *http.Cookie) bool {
		return cookie.Name == config.RefreshCookieKey
	})
	suite.Require().NotEqual(-1, newCookieIndex, "expected a refresh token cookie from the second login")
	newRefreshCookie := secondLoginResponse.Cookies()[newCookieIndex]

	secondRefreshRequest, err := http.NewRequest("POST", suite.testServer.URL+"/api/refresh-tokens", bytes.NewBuffer([]byte{}))
	suite.Require().NoError(err)
	secondRefreshRequest.AddCookie(newRefreshCookie)

	secondRefreshResponse, err := http.DefaultClient.Do(secondRefreshRequest)
	suite.Require().NoError(err)
	defer func() { _ = secondRefreshResponse.Body.Close() }()
	suite.Equal(http.StatusOK, secondRefreshResponse.StatusCode,
		"a refresh token issued after the password change should be accepted")
}

func (suite *authRouterSuite) TestChangePassword_WrongOldPassword_Negative() {
	resident := models.Resident{
		ID:                 "B9999998",
		FirstName:          "Change",
		LastName:           "Password",
		Phone:              "1234567890",
		Email:              "change-password-negative@example.com",
		Password:           "oldPassDEF",
		UnlimDays:          util.ToPtr(false),
		AmtParkingDaysUsed: util.ToPtr(0),
	}
	_, err := suite.app.ResidentService.Create(adminActor, resident)
	suite.Require().NoError(err)

	session, err := suite.login(resident.ID, resident.Password)
	suite.Require().NoError(err)

	requestBody := []byte(`{"oldPassword":"wrongPassword","newPassword":"newPassXYZ"}`)
	request, err := http.NewRequest("PUT", suite.testServer.URL+"/api/user/password", bytes.NewBuffer(requestBody))
	suite.Require().NoError(err)
	request.Header.Set("Authorization", "Bearer "+session.AccessToken)

	response, err := http.DefaultClient.Do(request)
	suite.Require().NoError(err)
	defer func() { _ = response.Body.Close() }()
	suite.Equal(http.StatusUnauthorized, response.StatusCode)

	_, err = suite.login(resident.ID, resident.Password)
	suite.NoError(err, "password should be unchanged")
}

func (suite *authRouterSuite) TestResetPassword_Positive() {
	resident := models.Resident{
		ID:                 "B9999997",
		FirstName:          "Confirm",
		LastName:           "Reset",
		Phone:              "1234567890",
		Email:              "confirm-reset-positive@example.com",
		Password:           "oldPassGHI",
		UnlimDays:          util.ToPtr(false),
		AmtParkingDaysUsed: util.ToPtr(0),
	}
	_, err := suite.app.ResidentService.Create(adminActor, resident)
	suite.Require().NoError(err)

	resetToken, err := suite.app.JWTService.NewResetPasswordToken(resident.ID)
	suite.Require().NoError(err)

	requestBody := fmt.Appendf(nil, `{"token":"%s","newPassword":"freshPassJKL"}`, resetToken)
	request, err := http.NewRequest("POST", suite.testServer.URL+"/api/password-reset", bytes.NewBuffer(requestBody))
	suite.Require().NoError(err)

	response, err := http.DefaultClient.Do(request)
	suite.Require().NoError(err)
	defer func() { _ = response.Body.Close() }()
	suite.Equal(http.StatusOK, response.StatusCode)

	_, err = suite.login(resident.ID, "freshPassJKL")
	suite.NoError(err, "should be able to login with the password set via the reset flow")
}

func (suite *authRouterSuite) TestResetPassword_InvalidToken_Negative() {
	requestBody := []byte(`{"token":"garbage","newPassword":"x"}`)
	request, err := http.NewRequest("POST", suite.testServer.URL+"/api/password-reset", bytes.NewBuffer(requestBody))
	suite.Require().NoError(err)

	response, err := http.DefaultClient.Do(request)
	suite.Require().NoError(err)
	defer func() { _ = response.Body.Close() }()
	suite.Equal(http.StatusUnauthorized, response.StatusCode)
}

// TestResetToken_RejectedAsBearerAccessToken_Negative is the core regression test for this fix:
// a password-reset token (the kind embedded in the reset email) must not work as a normal session token.
func (suite *authRouterSuite) TestResetToken_RejectedAsBearerAccessToken_Negative() {
	resetToken, err := suite.app.JWTService.NewResetPasswordToken(models.TestResident.ID)
	suite.Require().NoError(err)

	request, err := http.NewRequest("GET", suite.testServer.URL+"/api/hello", nil)
	suite.Require().NoError(err)
	request.Header.Set("Authorization", "Bearer "+resetToken)

	response, err := http.DefaultClient.Do(request)
	suite.Require().NoError(err)
	defer func() { _ = response.Body.Close() }()
	suite.Equal(http.StatusUnauthorized, response.StatusCode)
}

// TestNormalAccessToken_RejectedAtPasswordResetEndpoint_Negative is the symmetric check: a normal
// login session token must not be usable to drive the reset-confirmation flow either.
func (suite *authRouterSuite) TestNormalAccessToken_RejectedAtPasswordResetEndpoint_Negative() {
	session, err := suite.login(models.TestResident.ID, models.TestResident.Password)
	suite.Require().NoError(err)

	requestBody := fmt.Appendf(nil, `{"token":"%s","newPassword":"x"}`, session.AccessToken)
	request, err := http.NewRequest("POST", suite.testServer.URL+"/api/password-reset", bytes.NewBuffer(requestBody))
	suite.Require().NoError(err)

	response, err := http.DefaultClient.Do(request)
	suite.Require().NoError(err)
	defer func() { _ = response.Body.Close() }()
	suite.Equal(http.StatusUnauthorized, response.StatusCode)
}

// helpers
func checkAccessToken(jwtService app.JWTService, token string, expectedUser models.User) error {
	if token == "" {
		return fmt.Errorf("accessToken was empty")
	} else if payload, err := jwtService.ParseAccess(token); err != nil {
		return fmt.Errorf("error parsing access token (%s): %v", token, err)
	} else if expectedUser.ID != payload.ID {
		return fmt.Errorf("user id (%s) was not the same to access payload id (%s)", expectedUser.ID, payload.ID)
	} else if expectedUser.Role != payload.Role {
		return fmt.Errorf("user role (%v) was not the same to access payload role (%v)", expectedUser.Role, payload.Role)
	}

	return nil
}

func checkRefreshToken(jwtService app.JWTService, cookies []*http.Cookie, expectedID string, expectedVersion int) error {
	index := util.Find(cookies, func(cookie *http.Cookie) bool {
		return cookie.Name == config.RefreshCookieKey
	})
	if index == -1 {
		return fmt.Errorf("cookie with key of %s not found", config.RefreshCookieKey)
	}
	refreshCookie := cookies[index]

	if payload, err := jwtService.ParseRefresh(refreshCookie.Value); err != nil {
		return fmt.Errorf("error parsing refresh token (%s): %v", refreshCookie.Value, err)
	} else if expectedID != payload.ID {
		return fmt.Errorf("user id (%s) was not the same to refresh payload id (%s)", expectedID, payload.ID)
	} else if expectedVersion != payload.TokenVersion {
		return fmt.Errorf("user version (%v) was not the same to refresh payload version (%v)", expectedVersion, payload.TokenVersion)
	}

	return nil
}
