package app

import (
	"context"
	"errors"
	"fmt"

	"github.com/dannyvelas/parkspot-backend/models"
	"github.com/dannyvelas/parkspot-backend/util"
	"github.com/rs/zerolog/log"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	jwtService      JWTService
	adminService    AdminService
	residentService ResidentService
	mailerService   MailerService
}

func NewAuthService(
	jwtService JWTService,
	adminService AdminService,
	residentService ResidentService,
	mailerService MailerService,
) AuthService {
	return AuthService{
		jwtService:      jwtService,
		adminService:    adminService,
		residentService: residentService,
		mailerService:   mailerService,
	}
}

type Session struct {
	User        models.User `json:"user"`
	AccessToken string      `json:"accessToken"`
}

func (a AuthService) Login(id, password string) (Session, string, error) {
	loginable, err := a.getUser(id)
	var notFound NotFound
	if errors.As(err, &notFound) {
		return Session{}, "", Unauthorized{}
	} else if err != nil {
		return Session{}, "", fmt.Errorf("auth_service.login: error querying repo: %w", err)
	}

	if err := bcrypt.CompareHashAndPassword(
		[]byte(loginable.GetPassword()),
		[]byte(password),
	); err != nil {
		return Session{}, "", Unauthorized{}
	}

	user := loginable.AsUser()

	// generate tokens
	refreshToken, err := a.jwtService.NewRefresh(user.ID, user.TokenVersion)
	if err != nil {
		return Session{}, "", fmt.Errorf("auth_service.login: %w: %v", ErrJWTGenerating, err)
	}

	accessToken, err := a.jwtService.NewAccess(user.ID, user.Role)
	if err != nil {
		return Session{}, "", fmt.Errorf("auth_service.login: %w: %v", ErrJWTGenerating, err)
	}

	return Session{user, accessToken}, refreshToken, nil
}

func (a AuthService) RefreshTokens(refreshTokenString string) (Session, string, error) {
	refreshPayload, err := a.jwtService.ParseRefresh(refreshTokenString)
	if err != nil {
		return Session{}, "", err
	}

	loginable, err := a.getUser(refreshPayload.ID)
	var notFound NotFound
	if errors.As(err, &notFound) {
		return Session{}, "", Unauthorized{}
	} else if err != nil {
		return Session{}, "", fmt.Errorf("auth_service.refreshTokens: error querying repo: %w", err)
	}

	userFromDB := loginable.AsUser()
	if userFromDB.TokenVersion != refreshPayload.TokenVersion {
		log.Debug().
			Int("dbTokenVersion", userFromDB.TokenVersion).
			Int("tokenVersion", refreshPayload.TokenVersion).
			Msgf("token version not same")
		return Session{}, "", Unauthorized{}
	}

	// generate tokens
	refreshToken, err := a.jwtService.NewRefresh(userFromDB.ID, userFromDB.TokenVersion)
	if err != nil {
		return Session{}, "", fmt.Errorf("auth_service.refreshTokens: %w: %v", ErrJWTGenerating, err)
	}

	accessToken, err := a.jwtService.NewAccess(userFromDB.ID, userFromDB.Role)
	if err != nil {
		return Session{}, "", fmt.Errorf("auth_service.refreshTokens: %w: %v", ErrJWTGenerating, err)
	}

	return Session{userFromDB, accessToken}, refreshToken, nil
}

func (a AuthService) SendResetPasswordEmail(ctx context.Context, id string) error {
	loginable, err := a.getUser(id)
	var notFound NotFound
	if errors.As(err, &notFound) {
		// purposely not returning an error so that this endpoint can't be used to check whether an account exists
		return nil
	} else if err != nil {
		return fmt.Errorf("auth_service.sendResetPasswordEmail: error querying repo: %w", err)
	}

	user := loginable.AsUser()

	resetToken, err := a.jwtService.NewResetPasswordToken(user.ID)
	if err != nil {
		return fmt.Errorf("auth_service.sendResetPasswordEmail: %w: %v", ErrJWTGenerating, err)
	}

	if err := a.mailerService.SendResetPasswordEmail(ctx, user, resetToken); err != nil {
		return fmt.Errorf("auth_service.sendResetPasswordEmail: %w", err)
	}

	return nil
}

func (a AuthService) ResetPassword(resetToken, newPassword string) error {
	id, err := a.jwtService.ParseResetPasswordToken(resetToken)
	if err != nil {
		return err
	}

	return a.setPassword(id, newPassword)
}

func (a AuthService) ChangePassword(id, oldPassword, newPassword string) error {
	loginable, err := a.getUser(id)
	var notFound NotFound
	if errors.As(err, &notFound) {
		return Unauthorized{}
	} else if err != nil {
		return fmt.Errorf("auth_service.changePassword: error querying repo: %w", err)
	}

	if err := bcrypt.CompareHashAndPassword(
		[]byte(loginable.GetPassword()),
		[]byte(oldPassword),
	); err != nil {
		return Unauthorized{Message: "old password is incorrect"}
	}

	return a.setPassword(id, newPassword)
}

func (a AuthService) setPassword(id, newPass string) error {
	if newPass == "" {
		return InvalidFields{Message: "One or more missing fields: password"}
	}

	var err error
	if models.IsResidentID(id) {
		_, err = a.residentService.update(models.ResidentPatch{ID: id, Password: util.ToPtr(newPass)})
	} else {
		_, err = a.adminService.Update(models.AdminPatch{ID: id, Password: util.ToPtr(newPass)})
	}

	if err != nil {
		return fmt.Errorf("authService.setPassword: error updating password: %w", err)
	}

	// invalidate any other outstanding sessions now that the password has changed
	if models.IsResidentID(id) {
		err = a.residentService.IncrementTokenVersion(id)
	} else {
		err = a.adminService.IncrementTokenVersion(id)
	}

	if err != nil {
		return fmt.Errorf("authService.setPassword: error incrementing token version: %w", err)
	}

	return nil
}

func (a AuthService) getUser(id string) (models.Loginable, error) {
	// i wanted to define an interface that both adminService and residentService implement:
	// type UserService interface { GetOne(id string) (models.Loginable, error) }
	// but adminService and residentService cannot implement the GetOne function
	// because they return different types (models.Admin) and (models.User).
	// and, go mandates that structs must return the same exact type to implement a common interface
	if models.IsResidentID(id) {
		return a.residentService.getOne(id)
	} else {
		return a.adminService.GetOne(id)
	}
}
