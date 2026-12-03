package app

import (
	"fmt"

	"github.com/dannyvelas/parkspot-backend/config"
	"github.com/dannyvelas/parkspot-backend/storage"
)

type App struct {
	Database        storage.Database
	JWTService      JWTService
	AuthService     AuthService
	AdminService    AdminService
	ResidentService ResidentService
	VisitorService  VisitorService
	CarService      CarService
	PermitService   PermitService
}

func NewApp(c config.Config, database storage.Database) (App, error) {
	// services
	jwtService := NewJWTService(c.Token)
	adminService := NewAdminService(database.AdminRepo())
	residentService := NewResidentService(database.ResidentRepo())
	mailerService, err := NewMailerService(c.HTTP.FrontendURL, c.OAuth)
	if err != nil {
		return App{}, fmt.Errorf("app.NewApp: %w", err)
	}
	authService := NewAuthService(jwtService, adminService, residentService, mailerService)
	visitorService := NewVisitorService(database.VisitorRepo())
	carService := NewCarService(database.CarRepo(), database.ResidentRepo())
	permitService := NewPermitService(database.PermitRepo(), database.ResidentRepo(), carService)

	return App{
		Database:        database,
		JWTService:      jwtService,
		AuthService:     authService,
		AdminService:    adminService,
		ResidentService: residentService,
		VisitorService:  visitorService,
		CarService:      carService,
		PermitService:   permitService,
	}, nil
}
