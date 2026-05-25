package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/domain"
	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/repository"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type fakeUserRepo struct {
	byEmail map[string]domain.User
	byID    map[int64]domain.User
}

func (f *fakeUserRepo) GetByEmail(_ context.Context, email string) (domain.User, error) {
	u, ok := f.byEmail[email]
	if !ok {
		return domain.User{}, repository.ErrNotFound
	}
	return u, nil
}

func (f *fakeUserRepo) GetByID(_ context.Context, id int64) (domain.User, error) {
	u, ok := f.byID[id]
	if !ok {
		return domain.User{}, repository.ErrNotFound
	}
	return u, nil
}

func mustHashPassword(t *testing.T, password string) string {
	t.Helper()
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}
	return string(hash)
}

func TestAuthService_Login_validReturnsToken(t *testing.T) {
	const (
		email    = "superadmin@league.local"
		password = "user1234"
		secret   = "test-jwt-secret"
	)
	hash := mustHashPassword(t, password)
	user := domain.User{
		ID:           1,
		Email:        email,
		PasswordHash: hash,
		Role:         domain.RoleSuperAdmin,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}
	repo := &fakeUserRepo{byEmail: map[string]domain.User{email: user}, byID: map[int64]domain.User{1: user}}
	svc := NewAuthService(repo, secret, 60)

	result, err := svc.Login(context.Background(), email, password)
	if err != nil {
		t.Fatalf("Login: %v", err)
	}
	if result.AccessToken == "" {
		t.Fatal("expected access token")
	}
	if result.TokenType != "Bearer" || result.ExpiresIn != 3600 {
		t.Fatalf("result = %+v", result)
	}
	if result.User.Email != email || result.User.Role != domain.RoleSuperAdmin {
		t.Fatalf("user = %+v", result.User)
	}
}

func TestAuthService_Login_invalidPassword(t *testing.T) {
	email := "arsenal.admin@league.local"
	hash := mustHashPassword(t, "user1234")
	user := domain.User{ID: 2, Email: email, PasswordHash: hash, Role: domain.RoleTeamAdmin}
	repo := &fakeUserRepo{byEmail: map[string]domain.User{email: user}}
	svc := NewAuthService(repo, "secret", 60)

	_, err := svc.Login(context.Background(), email, "wrong-password")
	if !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("expected ErrInvalidCredentials, got %v", err)
	}
}

func TestAuthService_Login_unknownEmail(t *testing.T) {
	svc := NewAuthService(&fakeUserRepo{byEmail: map[string]domain.User{}}, "secret", 60)

	_, err := svc.Login(context.Background(), "missing@league.local", "user1234")
	if !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("expected ErrInvalidCredentials, got %v", err)
	}
}

func TestAuthService_Login_tokenContainsExpectedClaims(t *testing.T) {
	const (
		email    = "chelsea.admin@league.local"
		password = "user1234"
		secret   = "claims-test-secret"
	)
	teamID := int64(2)
	hash := mustHashPassword(t, password)
	user := domain.User{
		ID:           3,
		Email:        email,
		PasswordHash: hash,
		Role:         domain.RoleTeamAdmin,
		TeamID:       &teamID,
	}
	repo := &fakeUserRepo{byEmail: map[string]domain.User{email: user}}
	svc := NewAuthService(repo, secret, 30)

	result, err := svc.Login(context.Background(), email, password)
	if err != nil {
		t.Fatalf("Login: %v", err)
	}

	parsed, err := svc.ParseToken(result.AccessToken)
	if err != nil {
		t.Fatalf("ParseToken: %v", err)
	}
	if parsed.ID != 3 || parsed.Email != email || parsed.Role != domain.RoleTeamAdmin {
		t.Fatalf("parsed user = %+v", parsed)
	}
	if parsed.TeamID == nil || *parsed.TeamID != teamID {
		t.Fatalf("team_id = %v", parsed.TeamID)
	}

	claims := &authClaims{}
	_, err = jwt.ParseWithClaims(result.AccessToken, claims, func(token *jwt.Token) (any, error) {
		return []byte(secret), nil
	})
	if err != nil {
		t.Fatalf("jwt parse: %v", err)
	}
	if claims.Subject != "3" || claims.Email != email || claims.Role != domain.RoleTeamAdmin {
		t.Fatalf("claims = %+v", claims)
	}
	if claims.ExpiresAt == nil || claims.IssuedAt == nil {
		t.Fatal("expected exp and iat claims")
	}
}
