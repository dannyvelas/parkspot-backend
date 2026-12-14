package models

import (
	"regexp"
)

type Resident struct {
	ID                 string `json:"id"`
	FirstName          string `json:"firstName"`
	LastName           string `json:"lastName"`
	Phone              string `json:"phone"`
	Email              string `json:"email"`
	Password           string `json:"password"`
	UnlimDays          *bool  `json:"unlimDays"`
	AmtParkingDaysUsed *int   `json:"amtParkingDaysUsed"`
	TokenVersion       *int   `json:"-"`
}

func NewResident(
	id string,
	firstName string,
	lastName string,
	phone string,
	email string,
	password string,
	unlimDays bool,
	amtParkingDaysUsed int,
	tokenVersion int,
) Resident {
	return Resident{
		ID:                 id,
		FirstName:          firstName,
		LastName:           lastName,
		Phone:              phone,
		Email:              email,
		Password:           password,
		UnlimDays:          &unlimDays,
		AmtParkingDaysUsed: &amtParkingDaysUsed,
		TokenVersion:       &tokenVersion,
	}
}

type CreateResidentRequest struct {
	ID        string `json:"id"`
	FirstName string `json:"firstName"`
	LastName  string `json:"lastName"`
	Phone     string `json:"phone"`
	Email     string `json:"email"`
	Password  string `json:"password"`
	UnlimDays *bool  `json:"unlimDays"`
}

type ResidentPatch struct {
	ID                 string  `json:"id"`
	FirstName          *string `json:"firstName"`
	LastName           *string `json:"lastName"`
	Phone              *string `json:"phone"`
	Email              *string `json:"email"`
	Password           *string `json:"-"`
	UnlimDays          *bool   `json:"unlimDays"`
	AmtParkingDaysUsed *int    `json:"amtParkingDaysUsed"`
}

type ResidentFilter struct {
	ID        *string
	FirstName *string
	LastName  *string
	Phone     *string
	Email     *string
	Search    string
}

func (m Resident) GetPassword() string {
	return m.Password
}

func (m Resident) AsUser() User {
	return NewUser(m.ID, m.FirstName, m.LastName, m.Email, ResidentRole, *m.TokenVersion)
}

func IsResidentID(s string) bool {
	return regexp.MustCompile(`^(B|T)\d{7}$`).MatchString(s)
}
