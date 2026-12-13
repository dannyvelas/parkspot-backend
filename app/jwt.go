package app

import (
	"errors"
	"time"

	"github.com/dannyvelas/parkspot-backend/config"
	"github.com/dannyvelas/parkspot-backend/errs"
	"github.com/dannyvelas/parkspot-backend/models"
	"github.com/golang-jwt/jwt/v4"
)

var (
	ErrCastingJWTClaims     = errs.NewSentinel("ErrCastingJWTClaims", "jwt: Failed to cast JWT to JWTClaims struct")
	ErrInvalidToken         = errs.NewSentinel("ErrInvalidToken", "jwt: Invalid Token")
	ErrEmptyAccessPayload   = errs.NewSentinel("ErrEmptyAccessPayload", "jwt: access payload decoded empty")
	ErrEmptyRefreshPayload  = errs.NewSentinel("ErrEmptyRefreshPayload", "jwt: refresh payload decoded empty")
	ErrEmptyResetPasswordID = errs.NewSentinel("ErrEmptyResetPasswordID", "jwt: reset password id decoded empty")
)

type JWTService struct {
	accessSecret  []byte
	refreshSecret []byte
	resetSecret   []byte
}

func NewJWTService(tokenConfig config.TokenConfig) JWTService {
	return JWTService{
		accessSecret:  []byte(tokenConfig.AccessSecret),
		refreshSecret: []byte(tokenConfig.RefreshSecret),
		resetSecret:   []byte(tokenConfig.ResetSecret),
	}
}

type accessClaims struct {
	Payload AccessPayload `json:"payload"`
	jwt.RegisteredClaims
}

type AccessPayload struct {
	ID   string      `json:"id"`
	Role models.Role `json:"role"`
}

type refreshClaims struct {
	Payload RefreshPayload `json:"payload"`
	jwt.RegisteredClaims
}

type RefreshPayload struct {
	ID           string `json:"id"`
	TokenVersion int    `json:"tokenVersion"`
}

type resetPasswordClaims struct {
	ID string `json:"id"`
	jwt.RegisteredClaims
}

func (jwtService JWTService) NewAccess(id string, role models.Role) (string, error) {
	claims := accessClaims{
		AccessPayload{id, role},
		jwt.RegisteredClaims{ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Minute * 15))},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	return token.SignedString(jwtService.accessSecret)
}

func (jwtService JWTService) NewRefresh(id string, tokenVersion int) (string, error) {
	claims := refreshClaims{
		RefreshPayload{id, tokenVersion},
		jwt.RegisteredClaims{ExpiresAt: jwt.NewNumericDate(time.Now().AddDate(0, 0, 7))}, // 7 days
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	return token.SignedString(jwtService.refreshSecret)
}

func (jwtService JWTService) ParseAccess(tokenString string) (AccessPayload, error) {
	token, err := jwt.ParseWithClaims(tokenString, &accessClaims{}, func(token *jwt.Token) (any, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("jwt: Not using SigningMethodHMAC")
		}

		return jwtService.accessSecret, nil
	})
	if err != nil {
		return AccessPayload{}, Unauthorized{}
	}

	if claims, ok := token.Claims.(*accessClaims); !ok {
		return AccessPayload{}, ErrCastingJWTClaims
	} else if !token.Valid {
		return AccessPayload{}, ErrInvalidToken
	} else if claims.Payload.ID == "" || claims.Payload.Role == "" {
		return AccessPayload{}, ErrEmptyAccessPayload
	} else {
		return claims.Payload, nil
	}
}

func (jwtService JWTService) NewResetPasswordToken(id string) (string, error) {
	claims := resetPasswordClaims{
		ID:               id,
		RegisteredClaims: jwt.RegisteredClaims{ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Minute * 15))},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	return token.SignedString(jwtService.resetSecret)
}

func (jwtService JWTService) ParseResetPasswordToken(tokenString string) (string, error) {
	token, err := jwt.ParseWithClaims(tokenString, &resetPasswordClaims{}, func(token *jwt.Token) (any, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("jwt: Not using SigningMethodHMAC")
		}

		return jwtService.resetSecret, nil
	})
	if err != nil {
		return "", Unauthorized{}
	}

	if claims, ok := token.Claims.(*resetPasswordClaims); !ok {
		return "", ErrCastingJWTClaims
	} else if !token.Valid {
		return "", ErrInvalidToken
	} else if claims.ID == "" {
		return "", ErrEmptyResetPasswordID
	} else {
		return claims.ID, nil
	}
}

func (jwtService JWTService) ParseRefresh(tokenString string) (RefreshPayload, error) {
	token, err := jwt.ParseWithClaims(tokenString, &refreshClaims{}, func(token *jwt.Token) (any, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("jwt: Not using SigningMethodHMAC")
		}

		return jwtService.refreshSecret, nil
	})
	if err != nil {
		return RefreshPayload{}, Unauthorized{}
	}

	if claims, ok := token.Claims.(*refreshClaims); !ok {
		return RefreshPayload{}, ErrCastingJWTClaims
	} else if !token.Valid {
		return RefreshPayload{}, ErrInvalidToken
	} else if claims.Payload.ID == "" {
		return RefreshPayload{}, ErrEmptyRefreshPayload
	} else {
		return claims.Payload, nil
	}
}
