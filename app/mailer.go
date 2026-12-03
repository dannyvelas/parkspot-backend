package app

import (
	"bytes"
	"context"
	"encoding/base64"
	"fmt"

	"github.com/dannyvelas/parkspot-backend/config"
	"github.com/dannyvelas/parkspot-backend/models"
	"golang.org/x/oauth2"
	"google.golang.org/api/gmail/v1"
	"google.golang.org/api/option"
)

type MailerService struct {
	frontendURL string
	gmail       *gmail.Service
}

func NewMailerService(frontendURL string, oauthConfig config.OAuthConfig) (MailerService, error) {
	gmailService, err := newGmailService(context.Background(), oauthConfig)
	if err != nil {
		return MailerService{}, fmt.Errorf("mailer_service.new: %w", err)
	}

	return MailerService{
		frontendURL: frontendURL,
		gmail:       gmailService,
	}, nil
}

func (m MailerService) SendResetPasswordEmail(ctx context.Context, toUser models.User, resetToken string) error {
	gmailMessage := m.resetPasswordMessage(toUser, resetToken)

	if _, err := m.gmail.Users.Messages.Send("me", gmailMessage).Context(ctx).Do(); err != nil {
		return fmt.Errorf("mailer_service.sendResetPasswordEmail: %w: %v", ErrSendingMail, err)
	}

	return nil
}

func newGmailService(ctx context.Context, oauthConfig config.OAuthConfig) (*gmail.Service, error) {
	config := &oauth2.Config{
		ClientID:     oauthConfig.ClientID,
		ClientSecret: oauthConfig.ClientSecret,
		RedirectURL:  oauthConfig.RedirectURL,
		Scopes:       []string{oauthConfig.Scope},
		Endpoint: oauth2.Endpoint{
			AuthURL:  oauthConfig.AuthURL,
			TokenURL: oauthConfig.TokenURL,
		},
	}

	token := &oauth2.Token{
		AccessToken:  oauthConfig.AccessToken,
		RefreshToken: oauthConfig.RefreshToken,
		TokenType:    oauthConfig.TokenType,
		Expiry:       oauthConfig.Expiry,
	}

	client := config.Client(ctx, token)

	service, err := gmail.NewService(ctx, option.WithHTTPClient(client))
	if err != nil {
		return nil, fmt.Errorf("unable to retrieve Gmail client: %w: %v", ErrGmailClient, err)
	}

	return service, nil
}

func (m MailerService) resetPasswordMessage(toUser models.User, resetToken string) *gmail.Message {
	body := &bytes.Buffer{}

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
    </body>`, m.frontendURL, resetToken)

	return &gmail.Message{Raw: base64.URLEncoding.EncodeToString(body.Bytes())}
}
