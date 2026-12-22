package domain

import (
	"context"
	"strings"

	anvilerrors "github.com/Kabhyan-Technologies/Anvil/core/errors"
)

// User is the aggregate root for the Users bounded context.
type User struct {
	ID    string `json:"id"`
	Email string `json:"email"`
}

// NewUser validates and creates a User entity.
func NewUser(id, email string) (User, error) {
	email = strings.TrimSpace(strings.ToLower(email))
	if !strings.Contains(email, "@") {
		return User{}, anvilerrors.Validation("valid email is required",
			anvilerrors.FieldError{Field: "email", Message: "must contain '@'"},
		)
	}
	return User{ID: id, Email: email}, nil
}

// UserRepository is the driven port for user persistence.
type UserRepository interface {
	Save(ctx context.Context, user User) error
	FindByID(ctx context.Context, id string) (User, error)
}
