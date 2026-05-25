package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/domain"
	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/repository"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

// ErrInvalidCredentials is returned when email or password does not match.
var ErrInvalidCredentials = errors.New("invalid email or password")

type authClaims struct {
	Email  string        `json:"email"`
	Role   domain.Role   `json:"role"`
	TeamID *int64        `json:"team_id,omitempty"`
	jwt.RegisteredClaims
}

// AuthServiceImpl verifies passwords and signs JWT access tokens.
type AuthServiceImpl struct {
	users  repository.UserRepository
	secret []byte
	ttl    time.Duration
}

// NewAuthService constructs an auth service with the given signing secret and TTL.
func NewAuthService(users repository.UserRepository, secret string, expiresInMinutes int) *AuthServiceImpl {
	if expiresInMinutes <= 0 {
		expiresInMinutes = 60
	}
	return &AuthServiceImpl{
		users:  users,
		secret: []byte(secret),
		ttl:    time.Duration(expiresInMinutes) * time.Minute,
	}
}

var _ AuthService = (*AuthServiceImpl)(nil)

// Login validates credentials and returns a signed JWT access token.
func (s *AuthServiceImpl) Login(ctx context.Context, email, password string) (LoginResult, error) {
	user, err := s.users.GetByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return LoginResult{}, ErrInvalidCredentials
		}
		return LoginResult{}, fmt.Errorf("find user: %w", err)
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return LoginResult{}, ErrInvalidCredentials
	}

	token, err := s.signToken(user)
	if err != nil {
		return LoginResult{}, err
	}

	return LoginResult{
		AccessToken: token,
		TokenType:   "Bearer",
		ExpiresIn:   int64(s.ttl.Seconds()),
		User:        user.Public(),
	}, nil
}

func (s *AuthServiceImpl) signToken(user domain.User) (string, error) {
	now := time.Now()
	expiresAt := now.Add(s.ttl)

	claims := authClaims{
		Email:  user.Email,
		Role:   user.Role,
		TeamID: user.TeamID,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   fmt.Sprintf("%d", user.ID),
			ExpiresAt: jwt.NewNumericDate(expiresAt),
			IssuedAt:  jwt.NewNumericDate(now),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString(s.secret)
	if err != nil {
		return "", fmt.Errorf("sign token: %w", err)
	}
	return signed, nil
}

// ParseToken validates a JWT and returns the embedded user identity (for middleware).
func (s *AuthServiceImpl) ParseToken(tokenString string) (domain.User, error) {
	claims := &authClaims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (any, error) {
		if token.Method != jwt.SigningMethodHS256 {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return s.secret, nil
	})
	if err != nil {
		return domain.User{}, fmt.Errorf("parse token: %w", err)
	}
	if !token.Valid {
		return domain.User{}, errors.New("invalid token")
	}

	userID, err := parseSubjectUserID(claims.Subject)
	if err != nil {
		return domain.User{}, err
	}

	return domain.User{
		ID:     userID,
		Email:  claims.Email,
		Role:   claims.Role,
		TeamID: claims.TeamID,
	}, nil
}

func parseSubjectUserID(subject string) (int64, error) {
	var id int64
	if _, err := fmt.Sscanf(subject, "%d", &id); err != nil || id <= 0 {
		return 0, fmt.Errorf("invalid token subject")
	}
	return id, nil
}
