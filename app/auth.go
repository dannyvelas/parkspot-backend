package app

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"fmt"

	"github.com/dannyvelas/parkspot-backend/config"
	"github.com/dannyvelas/parkspot-backend/errs"
	"github.com/dannyvelas/parkspot-backend/models"
	"github.com/dannyvelas/parkspot-backend/storage"
	"github.com/rs/zerolog/log"
	"golang.org/x/crypto/bcrypt"
	"golang.org/x/oauth2"
	"google.golang.org/api/gmail/v1"
	"google.golang.org/api/option"
)

type AuthService struct {
	jwtService      JWTService
	adminService    AdminService
	residentService ResidentService
	httpConfig      config.HTTPConfig
	oauthConfig     config.OAuthConfig
}

func NewAuthService(
	jwtService JWTService,
	adminService AdminService,
	residentService ResidentService,
	httpConfig config.HTTPConfig,
	oauthConfig config.OAuthConfig,
) AuthService {
	return AuthService{
		jwtService:      jwtService,
		adminService:    adminService,
		residentService: residentService,
		httpConfig:      httpConfig,
		oauthConfig:     oauthConfig,
	}
}

type Session struct {
	User        models.User `json:"user"`
	AccessToken string      `json:"accessToken"`
}

func (a AuthService) Login(id, password string) (Session, string, error) {
	loginable, err := a.getUser(id)
	if errors.Is(err, storage.NotFound) {
		return Session{}, "", errs.Unauthorized
	} else if err != nil {
		return Session{}, "", fmt.Errorf("auth_service.login: error querying repo: %w", err)
	}

	if err := bcrypt.CompareHashAndPassword(
		[]byte(loginable.GetPassword()),
		[]byte(password),
	); err != nil {
		return Session{}, "", errs.Unauthorized
	}

	user := loginable.AsUser()

	// generate tokens
	refreshToken, err := a.jwtService.NewRefresh(user)
	if err != nil {
		return Session{}, "", fmt.Errorf("auth_service.login: %w: %v", ErrJWTGenerating, err)
	}

	accessToken, err := a.jwtService.NewAccess(user.ID, user.Role)
	if err != nil {
		return Session{}, "", fmt.Errorf("auth_service.login: %w: %v", ErrJWTGenerating, err)
	}

	return Session{user, accessToken}, refreshToken, nil
}

func (a AuthService) RefreshTokens(user models.User) (Session, string, error) {
	loginable, err := a.getUser(user.ID)
	if errors.Is(err, storage.NotFound) {
		return Session{}, "", errs.Unauthorized
	} else if err != nil {
		return Session{}, "", fmt.Errorf("auth_service.refreshTokens: error querying repo: %w", err)
	}

	userFromDB := loginable.AsUser()
	if userFromDB.TokenVersion != user.TokenVersion {
		log.Debug().
			Int("dbTokenVersion", userFromDB.TokenVersion).
			Int("tokenVersion", user.TokenVersion).
			Msgf("token version not same")
		return Session{}, "", errs.Unauthorized
	}

	// generate tokens
	refreshToken, err := a.jwtService.NewRefresh(user)
	if err != nil {
		return Session{}, "", fmt.Errorf("auth_service.refreshTokens: %w: %v", ErrJWTGenerating, err)
	}

	accessToken, err := a.jwtService.NewAccess(user.ID, user.Role)
	if err != nil {
		return Session{}, "", fmt.Errorf("auth_service.refreshTokens: %w: %v", ErrJWTGenerating, err)
	}

	return Session{user, accessToken}, refreshToken, nil
}

func (a AuthService) SendResetPasswordEmail(ctx context.Context, id string) error {
	loginable, err := a.getUser(id)
	if errors.Is(err, storage.NotFound) {
		// purposely not returning an error so that this endpoint can't be used to check whether an account exists
		return nil
	} else if err != nil {
		return fmt.Errorf("auth_service.sendResetPasswordEmail: error querying repo: %w", err)
	}

	service, err := a.getGmailService(ctx)
	if err != nil {
		return fmt.Errorf("auth_service.sendResetPasswordEmail: %w", err)
	}

	gmailMessage, err := a.createGmailMessage(loginable.AsUser())
	if err != nil {
		return fmt.Errorf("auth_service.sendResetPasswordEmail: %w", err)
	}

	_, err = service.Users.Messages.Send("me", gmailMessage).Do()
	if err != nil {
		return fmt.Errorf("auth_service.sendResetPasswordEmail: %w: %v", ErrSendingMail, err)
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
	if errors.Is(err, storage.NotFound) {
		return errs.Unauthorized
	} else if err != nil {
		return fmt.Errorf("auth_service.changePassword: error querying repo: %w", err)
	}

	if err := bcrypt.CompareHashAndPassword(
		[]byte(loginable.GetPassword()),
		[]byte(oldPassword),
	); err != nil {
		return errs.NewUnauthorized("old password is incorrect")
	}

	return a.setPassword(id, newPassword)
}

func (a AuthService) setPassword(id, newPass string) error {
	if id == "" {
		return errs.MissingIDField
	} else if newPass == "" {
		return errs.EmptyFields("password")
	}

	isAdmin := models.IsResidentID(id) != nil

	var err error
	if isAdmin {
		_, err = a.adminService.Update(models.Admin{ID: id, Password: newPass})
	} else {
		_, err = a.residentService.Update(models.Resident{ID: id, Password: newPass})
	}

	if err != nil {
		return fmt.Errorf("authService.setPassword: error updating password: %w", err)
	}

	// invalidate any other outstanding sessions now that the password has changed
	if isAdmin {
		err = a.adminService.IncrementTokenVersion(id)
	} else {
		err = a.residentService.IncrementTokenVersion(id)
	}

	if err != nil {
		return fmt.Errorf("authService.setPassword: error incrementing token version: %w", err)
	}

	return nil
}

func (a AuthService) getGmailService(ctx context.Context) (*gmail.Service, error) {
	config := &oauth2.Config{
		ClientID:     a.oauthConfig.ClientID,
		ClientSecret: a.oauthConfig.ClientSecret,
		RedirectURL:  a.oauthConfig.RedirectURL,
		Scopes:       []string{a.oauthConfig.Scope},
		Endpoint: oauth2.Endpoint{
			AuthURL:  a.oauthConfig.AuthURL,
			TokenURL: a.oauthConfig.TokenURL,
		},
	}

	token := &oauth2.Token{
		AccessToken:  a.oauthConfig.AccessToken,
		RefreshToken: a.oauthConfig.RefreshToken,
		TokenType:    a.oauthConfig.TokenType,
		Expiry:       a.oauthConfig.Expiry,
	}

	client := config.Client(ctx, token)

	service, err := gmail.NewService(ctx, option.WithHTTPClient(client))
	if err != nil {
		return nil, fmt.Errorf("unable to retrieve Gmail client: %w: %v", ErrGmailClient, err)
	}

	return service, nil
}

func (a AuthService) createGmailMessage(toUser models.User) (*gmail.Message, error) {
	body := &bytes.Buffer{}

	token, err := a.jwtService.NewResetPasswordToken(toUser.ID)
	if err != nil {
		return nil, fmt.Errorf("error generating JWT: %w: %v", ErrJWTGenerating, err)
	}

	fmt.Fprintf(body, "From: Park Spot <parkspotapplication@gmail.com>\r\n")
	fmt.Fprintf(body, "To: %s %s <%s>\r\n", toUser.FirstName, toUser.LastName, toUser.Email)
	fmt.Fprintf(body, "Subject: Password Reset\r\n")
	fmt.Fprintf(body, "MIME-Version: 1.0\r\n")
	fmt.Fprintf(body, "Content-Type: text/html\r\n")
	fmt.Fprintf(body, `
    <body style='text-align: center;'>
        <h1>Password Reset</h1>
        <p>Hi, a password reset was requested.</p>
        <p>If you sent the request, please click the button below to reset your password.
           Otherwise, you can ignore this email.</p>
        <a href='%s/reset-password?token=%s'>Reset Your Password</a>
    </body>`, a.httpConfig.FrontendURL, token)

	gmailMessage := &gmail.Message{Raw: base64.URLEncoding.EncodeToString(body.Bytes())}

	return gmailMessage, nil
}

func (a AuthService) getUser(id string) (models.Loginable, error) {
	// i wanted to define an interface that both adminService and residentService implement:
	// type UserService interface { GetOne(id string) (models.Loginable, error) }
	// but adminService and residentService cannot implement the GetOne function
	// because they return different types (models.Admin) and (models.User).
	// and, go mandates that structs must return the same exact type to implement a common interface
	if resCheckErr := models.IsResidentID(id); resCheckErr != nil {
		return a.adminService.GetOne(id)
	} else {
		return a.residentService.GetOne(id)
	}
}
