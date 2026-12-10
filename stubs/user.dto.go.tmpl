package user

import "time"

// RegisterInput is the request body for creating an account.
type RegisterInput struct {
	Name     string `json:"name" validate:"required,max=255"`
	Email    string `json:"email" validate:"required,email,max=255"`
	Password string `json:"password" validate:"required,min=8,max=128"`
}

// LoginInput is the request body for logging in.
type LoginInput struct {
	Email    string `json:"email" validate:"required,email,max=255"`
	Password string `json:"password" validate:"required,max=128"`
}

// UserResource is how a user looks in API responses. It never has the password.
type UserResource struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// NewUserResource maps a model to its API shape.
func NewUserResource(m *User) UserResource {
	return UserResource{ID: m.UUID, Name: m.Name, Email: m.Email, CreatedAt: m.CreatedAt, UpdatedAt: m.UpdatedAt}
}

// SessionResource is the answer to register and login: send Token back as
// "Authorization: Bearer <token>".
type SessionResource struct {
	Token     string       `json:"token"`
	ExpiresAt time.Time    `json:"expires_at"`
	User      UserResource `json:"user"`
}
