package models

type Admin struct {
	ID           string `json:"id"`
	FirstName    string `json:"firstName"`
	LastName     string `json:"lastName"`
	Email        string `json:"email"`
	Password     string `json:"-"`
	IsPrivileged bool   `json:"isPrivileged"`
	TokenVersion *int   `json:"-"`
}

type AdminPatch struct {
	ID           string  `json:"id"`
	FirstName    *string `json:"firstName"`
	LastName     *string `json:"lastName"`
	Email        *string `json:"email"`
	Password     *string `json:"-"`
	IsPrivileged *bool   `json:"isPrivileged"`
}

func NewAdmin(id, firstName, lastName, email, password string, isPrivileged bool, tokenVersion int) Admin {
	return Admin{
		ID:           id,
		FirstName:    firstName,
		LastName:     lastName,
		Email:        email,
		Password:     password,
		IsPrivileged: isPrivileged,
		TokenVersion: &tokenVersion,
	}
}

func (a Admin) GetPassword() string {
	return a.Password
}

func (a Admin) AsUser() User {
	role := SecurityRole
	if a.IsPrivileged {
		role = AdminRole
	}

	return NewUser(a.ID, a.FirstName, a.LastName, a.Email, role, *a.TokenVersion)
}
