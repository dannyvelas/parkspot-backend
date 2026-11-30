package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/dannyvelas/parkspot-backend/app"
	"github.com/dannyvelas/parkspot-backend/config"
	"github.com/dannyvelas/parkspot-backend/errs"
	"github.com/rs/zerolog/log"
)

type authHandler struct {
	httpConfig  config.HTTPConfig
	jwtService  app.JWTService
	authService app.AuthService
}

func newAuthHandler(httpConfig config.HTTPConfig, jwtService app.JWTService, authService app.AuthService) authHandler {
	return authHandler{
		httpConfig:  httpConfig,
		jwtService:  jwtService,
		authService: authService,
	}
}

func (h authHandler) login() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var credentials struct {
			ID       string
			Password string
		}
		err := json.NewDecoder(r.Body).Decode(&credentials)
		if err != nil {
			respondError(w, r, Malformed("Credentials"))
			return
		}

		if credentials.ID == "" {
			respondError(w, r, MissingIDField)
			return
		}

		session, refreshToken, err := h.authService.Login(credentials.ID, credentials.Password)
		if err != nil {
			respondError(w, r, err)
			return
		}

		h.sendRefreshToken(w, refreshToken)

		respondJSON(w, r, http.StatusOK, session)
	}
}

func (h authHandler) logout() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cookie := http.Cookie{Name: config.RefreshCookieKey, Value: "deleted", HttpOnly: true, Path: "/", Expires: time.Unix(0, 0)}
		http.SetCookie(w, &cookie)

		respondJSON(w, r, http.StatusOK, message{"Successfully logged-out user"})
	}
}

func (h authHandler) refreshTokens() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie(config.RefreshCookieKey)
		if err != nil {
			log.Debug().Msgf("could not find cookie")
			respondError(w, r, errs.Unauthorized)
			return
		}

		refreshPayload, err := h.jwtService.ParseRefresh(cookie.Value)
		if err != nil {
			respondError(w, r, err)
			return
		}

		session, refreshToken, err := h.authService.RefreshTokens(refreshPayload)
		if err != nil {
			log.Debug().Msgf("could not have auth service refresh tokens: %v", err)
			respondError(w, r, err)
			return
		}

		h.sendRefreshToken(w, refreshToken)

		respondJSON(w, r, http.StatusOK, session)
	}
}

func (h authHandler) sendResetPasswordEmail() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		emailSentResponse := message{"If this account is in our database, instructions to" +
			" reset a password have been sent to the email associated with this account."}

		var payload struct{ ID string }
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			respondError(w, r, Malformed("id object"))
			return
		} else if payload.ID == "" {
			respondError(w, r, errs.EmptyFields("id"))
			return
		}

		if err := h.authService.SendResetPasswordEmail(r.Context(), payload.ID); err != nil {
			respondError(w, r, err)
			return
		}

		respondJSON(w, r, http.StatusOK, emailSentResponse)
	}
}

func (h authHandler) changePassword() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var payload struct {
			OldPassword string
			NewPassword string
		}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			respondError(w, r, Malformed("password object"))
			return
		}

		accessPayload, err := ctxGetAccessPayload(r.Context())
		if err != nil {
			respondError(w, r, fmt.Errorf("auth_handler.changePassword: error getting access payload: %w", err))
			return
		}

		if err := h.authService.ChangePassword(accessPayload.ID, payload.OldPassword, payload.NewPassword); err != nil {
			respondError(w, r, err)
			return
		}

		respondJSON(w, r, http.StatusOK, message{"Password has been successfully reset."})
	}
}

func (h authHandler) resetPassword() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var payload struct {
			Token       string
			NewPassword string
		}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			respondError(w, r, Malformed("reset password object"))
			return
		}

		if err := h.authService.ResetPassword(payload.Token, payload.NewPassword); err != nil {
			respondError(w, r, err)
			return
		}

		respondJSON(w, r, http.StatusOK, message{"Password has been successfully reset."})
	}
}

func (h authHandler) sendRefreshToken(w http.ResponseWriter, refreshToken string) {
	cookie := http.Cookie{
		Name:     config.RefreshCookieKey,
		Value:    refreshToken,
		HttpOnly: true,
		Path:     "/",
		Domain:   h.httpConfig.CookieDomain,
	}
	http.SetCookie(w, &cookie)
}
