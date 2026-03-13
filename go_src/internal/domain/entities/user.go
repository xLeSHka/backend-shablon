package entities

import (
	"fmt"
	"net/mail"
	"strings"
	"time"
	"unicode"

	"github.com/alexedwards/argon2id"
	"github.com/google/uuid"
)

type UserRole string

const (
	UserRoleAdmin        UserRole = "admin"
	UserRoleExperimenter UserRole = "experimenter"
	UserRoleApprover     UserRole = "approver"
	UserRoleViewer       UserRole = "viewer"
)

var Roles map[UserRole]UserRole = map[UserRole]UserRole{
	UserRoleAdmin:        UserRoleAdmin,
	UserRoleExperimenter: UserRoleExperimenter,
	UserRoleApprover:     UserRoleApprover,
	UserRoleViewer:       UserRoleViewer,
}

type User struct {
	ID              uuid.UUID
	Email           string
	NormalizedEmail string
	FullName        string
	PasswordHash    string
	Role            UserRole
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

func NewUser(email, fullName, password string, role UserRole) (*User, error) {
	if err := ValidateRole(role); err != nil {
		return nil, err
	}
	if err := ValidateEmail(email); err != nil {
		return nil, err
	}
	if err := validatePassword(password); err != nil {
		return nil, err
	}
	passwordHash, err := argon2id.CreateHash(password, argon2id.DefaultParams)
	if err != nil {
		return nil, &DomainError{
			Message: "failed to create hash for user",
			Err:     err,
		}
	}

	return &User{
		ID:              uuid.New(),
		Email:           email,
		NormalizedEmail: NormalizeEmail(email),
		FullName:        fullName,
		PasswordHash:    passwordHash,
		Role:            role,
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
	}, nil
}

func ValidateRole(role UserRole) error {
	switch role {
	case UserRoleAdmin, UserRoleExperimenter, UserRoleApprover, UserRoleViewer:
	default:
		return &DomainError{
			Message: fmt.Sprintf("unknown role: %s", role),
			Err:     ErrInvalidValue,
		}
	}
	return nil
}

func (u *User) NormalizeEmail(email string) string {
	return NormalizeEmail(email)
}

func (u *User) UpdateUser(email, password, fullName string) error {
	if err := ValidateEmail(email); err != nil && email != "" {
		return err
	}
	if err := validatePassword(password); err != nil && password != "" {
		return err
	}
	if fullName != "" {
		u.FullName = fullName
	}
	if password != "" {
		passwordHash, err := argon2id.CreateHash(password, argon2id.DefaultParams)
		if err != nil {
			return &DomainError{
				Message: "failed to create hash for user",
				Err:     err,
			}
		}
		u.PasswordHash = passwordHash
	}
	if email != "" {
		u.Email = email
		u.NormalizedEmail = NormalizeEmail(email)
	}
	u.UpdatedAt = time.Now()
	return nil
}

func (u *User) UpdateUserRole(role UserRole) error {
	if err := ValidateRole(role); err != nil && string(role) != "" {
		return err
	}
	u.Role = role
	u.UpdatedAt = time.Now()
	return nil
}

func ValidateEmail(email string) error {
	_, err := mail.ParseAddress(email)
	if err != nil {
		return &DomainError{
			Message: fmt.Sprintf("invalid email address: %s", email),
			Err:     ErrInvalidValue,
		}
	}
	return nil
}

func NormalizeEmail(email string) string {
	splittedEmail := strings.Split(email, "@")
	if strings.Contains(splittedEmail[1], "gmail.com") || strings.Contains(splittedEmail[1], "googlemail.com") {
		splittedEmail[0] = strings.ReplaceAll(splittedEmail[0], ".", "")
	}
	splittedEmail[0] = strings.Split(splittedEmail[0], "+")[0]
	return strings.ToLower(strings.Join(splittedEmail, "@"))
}

func validatePassword(password string) error {
	var hasLower, hasUpper, hasDigit, hasSpecial bool
	for _, char := range password {
		switch {
		case unicode.IsLower(char):
			hasLower = true
		case unicode.IsUpper(char):
			hasUpper = true
		case unicode.IsDigit(char):
			hasDigit = true
		case unicode.In(char, unicode.Symbol, unicode.Punct):
			hasSpecial = true
		}
	}
	if !hasLower || !hasUpper || !hasDigit || !hasSpecial {
		return &DomainError{
			Message: "invalid password",
			Err:     ErrInvalidValue,
		}
	}
	return nil
}
