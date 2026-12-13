package app

import (
	"testing"
	"time"

	"github.com/dannyvelas/parkspot-backend/config"
	"github.com/dannyvelas/parkspot-backend/models"
	"github.com/golang-jwt/jwt/v4"
	"github.com/stretchr/testify/require"
)

func newTestJWTService() JWTService {
	return NewJWTService(config.TokenConfig{
		AccessSecret:  "accessSecret",
		RefreshSecret: "refreshSecret",
		ResetSecret:   "resetSecret",
	})
}

func TestNewResetPasswordToken_RoundTrip(t *testing.T) {
	jwtService := newTestJWTService()

	token, err := jwtService.NewResetPasswordToken("B1234567")
	require.NoError(t, err)

	id, err := jwtService.ParseResetPasswordToken(token)
	require.NoError(t, err)
	require.Equal(t, "B1234567", id)
}

func TestNewRefresh_RoundTrip(t *testing.T) {
	jwtService := newTestJWTService()

	token, err := jwtService.NewRefresh("B1234567", 3)
	require.NoError(t, err)

	payload, err := jwtService.ParseRefresh(token)
	require.NoError(t, err)
	require.Equal(t, "B1234567", payload.ID)
	require.Equal(t, 3, payload.TokenVersion)
}

func TestParseRefresh_EmptyID_Negative(t *testing.T) {
	jwtService := newTestJWTService()

	token, err := jwtService.NewRefresh("", 0)
	require.NoError(t, err)

	_, err = jwtService.ParseRefresh(token)
	require.ErrorIs(t, err, ErrEmptyRefreshPayload)
}

func TestParseAccess_EmptyPayload_Negative(t *testing.T) {
	jwtService := newTestJWTService()

	token, err := jwtService.NewAccess("", "")
	require.NoError(t, err)

	_, err = jwtService.ParseAccess(token)
	require.ErrorIs(t, err, ErrEmptyAccessPayload)
}

func TestParseResetPasswordToken_EmptyID_Negative(t *testing.T) {
	jwtService := newTestJWTService()

	token, err := jwtService.NewResetPasswordToken("")
	require.NoError(t, err)

	_, err = jwtService.ParseResetPasswordToken(token)
	require.ErrorIs(t, err, ErrEmptyResetPasswordID)
}

func TestParseResetPasswordToken_Garbage_Negative(t *testing.T) {
	jwtService := newTestJWTService()

	_, err := jwtService.ParseResetPasswordToken("not-a-jwt")
	require.ErrorIs(t, err, Unauthorized{})
}

func TestParseResetPasswordToken_Expired_Negative(t *testing.T) {
	jwtService := newTestJWTService()

	claims := resetPasswordClaims{
		ID:               "B1234567",
		RegisteredClaims: jwt.RegisteredClaims{ExpiresAt: jwt.NewNumericDate(time.Now().Add(-time.Minute))},
	}
	expiredToken, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(jwtService.resetSecret)
	require.NoError(t, err)

	_, err = jwtService.ParseResetPasswordToken(expiredToken)
	require.ErrorIs(t, err, Unauthorized{})
}

func TestResetPasswordToken_RejectedByParseAccess_Negative(t *testing.T) {
	jwtService := newTestJWTService()

	resetToken, err := jwtService.NewResetPasswordToken("B1234567")
	require.NoError(t, err)

	_, err = jwtService.ParseAccess(resetToken)
	require.ErrorIs(t, err, Unauthorized{})
}

func TestAccessToken_RejectedByParseResetPasswordToken_Negative(t *testing.T) {
	jwtService := newTestJWTService()

	accessToken, err := jwtService.NewAccess("B1234567", models.ResidentRole)
	require.NoError(t, err)

	_, err = jwtService.ParseResetPasswordToken(accessToken)
	require.ErrorIs(t, err, Unauthorized{})
}
