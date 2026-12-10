package user

import (
	"context"
	"errors"
	"strings"

	"github.com/kazemmdev/gok/auth"
	"github.com/kazemmdev/gok/orm"
)

// Register creates an account and logs it in.
func Register(ctx context.Context, in RegisterInput) (SessionResource, error) {
	email := strings.ToLower(in.Email)
	if taken, err := emailTaken(ctx, email); err != nil {
		return SessionResource{}, err
	} else if taken {
		return SessionResource{}, ErrEmailTaken
	}
	hash, err := auth.HashPassword(in.Password)
	if err != nil {
		return SessionResource{}, err
	}
	m := User{Name: in.Name, Email: email, Password: hash}
	if err := orm.Create(ctx, &m); err != nil {
		// Someone may have taken the email since the check above.
		if taken, _ := emailTaken(ctx, email); taken {
			return SessionResource{}, ErrEmailTaken
		}
		return SessionResource{}, err
	}
	return newSession(ctx, &m)
}

// Login checks the credentials and returns a token.
func Login(ctx context.Context, in LoginInput) (SessionResource, error) {
	m, err := orm.FindBy[User](ctx, "email", strings.ToLower(in.Email))
	if errors.Is(err, orm.ErrNotFound) {
		m = &User{} // still check a password, so timing does not reveal who has an account
	} else if err != nil {
		return SessionResource{}, err
	}
	if !auth.CheckPassword(m.Password, in.Password) {
		return SessionResource{}, ErrInvalidCredentials
	}
	return newSession(ctx, m)
}

// CurrentUser returns the user the request's token belongs to.
func CurrentUser(ctx context.Context) (UserResource, error) {
	m, err := orm.FindBy[User](ctx, "uuid", auth.ID(ctx))
	if errors.Is(err, orm.ErrNotFound) {
		return UserResource{}, auth.ErrUnauthenticated // deleted since the token was issued
	}
	if err != nil {
		return UserResource{}, err
	}
	return NewUserResource(m), nil
}

func newSession(ctx context.Context, m *User) (SessionResource, error) {
	token, err := auth.Issue(ctx, m.UUID)
	if err != nil {
		return SessionResource{}, err
	}
	return SessionResource{Token: token.Value, ExpiresAt: token.ExpiresAt, User: NewUserResource(m)}, nil
}

func emailTaken(ctx context.Context, email string) (bool, error) {
	return orm.Query[User](ctx).Where("email", email).Exists()
}
