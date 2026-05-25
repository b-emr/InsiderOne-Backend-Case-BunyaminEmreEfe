package service

import (
	"context"

	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/domain"
)

// LoginResult is returned after a successful login (no password hash).
type LoginResult struct {
	AccessToken string
	TokenType   string
	ExpiresIn   int64
	User        domain.UserPublic
}

// AuthService authenticates users and issues access tokens.
type AuthService interface {
	Login(ctx context.Context, email, password string) (LoginResult, error)
	ParseToken(tokenString string) (domain.User, error)
}
