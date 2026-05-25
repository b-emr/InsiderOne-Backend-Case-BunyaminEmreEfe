package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/domain"
	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/repository"
	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/service"
	"golang.org/x/crypto/bcrypt"
)

type stubAuthService struct {
	loginResult service.LoginResult
	loginErr    error
	parseUser   domain.User
	parseErr    error
}

func (s *stubAuthService) Login(context.Context, string, string) (service.LoginResult, error) {
	return s.loginResult, s.loginErr
}

func (s *stubAuthService) ParseToken(string) (domain.User, error) {
	return s.parseUser, s.parseErr
}

var _ service.AuthService = (*stubAuthService)(nil)

func TestAuthHandler_Login_Success(t *testing.T) {
	svc := &stubAuthService{
		loginResult: service.LoginResult{
			AccessToken: "jwt-token",
			TokenType:   "Bearer",
			ExpiresIn:   3600,
			User: domain.UserPublic{
				ID:    1,
				Email: "superadmin@league.local",
				Role:  domain.RoleSuperAdmin,
			},
		},
	}
	h := AuthHandler{auth: svc}

	body := `{"email":"superadmin@league.local","password":"user1234"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewBufferString(body))
	rec := httptest.NewRecorder()

	h.Login(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}

	var resp map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp["access_token"] != "jwt-token" || resp["token_type"] != "Bearer" {
		t.Fatalf("token fields = %+v", resp)
	}
	if resp["expires_in"] != float64(3600) {
		t.Fatalf("expires_in = %v", resp["expires_in"])
	}
	user, ok := resp["user"].(map[string]any)
	if !ok || user["email"] != "superadmin@league.local" || user["role"] != "super_admin" {
		t.Fatalf("user = %+v", resp["user"])
	}
	if user["team_id"] != nil {
		t.Fatalf("expected null team_id, got %v", user["team_id"])
	}
}

func TestAuthHandler_Login_InvalidCredentials(t *testing.T) {
	h := AuthHandler{auth: &stubAuthService{loginErr: service.ErrInvalidCredentials}}

	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewBufferString(`{"email":"a@b.c","password":"x"}`))
	rec := httptest.NewRecorder()
	h.Login(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d", rec.Code)
	}
}

func TestAuthHandler_Login_InvalidJSON(t *testing.T) {
	h := AuthHandler{auth: &stubAuthService{}}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewBufferString(`{"email":""}`))
	rec := httptest.NewRecorder()
	h.Login(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d", rec.Code)
	}
}

func TestAuthHandler_Me_Success(t *testing.T) {
	teamID := int64(2)
	h := AuthHandler{auth: &stubAuthService{
		parseUser: domain.User{
			ID:     3,
			Email:  "chelsea.admin@league.local",
			Role:   domain.RoleTeamAdmin,
			TeamID: &teamID,
		},
	}}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
	req.Header.Set("Authorization", "Bearer test-token")
	rec := httptest.NewRecorder()

	h.Me(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var user map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &user); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if user["email"] != "chelsea.admin@league.local" || user["role"] != "team_admin" {
		t.Fatalf("user = %+v", user)
	}
	if user["team_id"] != float64(2) {
		t.Fatalf("team_id = %v", user["team_id"])
	}
}

func TestAuthHandler_Me_MissingToken(t *testing.T) {
	h := AuthHandler{auth: &stubAuthService{}}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
	rec := httptest.NewRecorder()
	h.Me(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d", rec.Code)
	}
}

func TestAuthHandler_Me_InvalidToken(t *testing.T) {
	repo := &authTestUserRepo{}
	authSvc := service.NewAuthService(repo, "me-test-secret", 60)
	h := AuthHandler{auth: authSvc}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
	req.Header.Set("Authorization", "Bearer not-a-valid-token")
	rec := httptest.NewRecorder()
	h.Me(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d", rec.Code)
	}
}

func TestAuthHandler_Login_IntegrationWithAuthService(t *testing.T) {
	hash := mustBcryptHash(t, "user1234")
	email := "superadmin@league.local"
	repo := &authTestUserRepo{
		byEmail: map[string]domain.User{
			email: {
				ID:           1,
				Email:        email,
				PasswordHash: hash,
				Role:         domain.RoleSuperAdmin,
				CreatedAt:    time.Now(),
				UpdatedAt:    time.Now(),
			},
		},
	}
	authSvc := service.NewAuthService(repo, "integration-secret", 60)
	h := AuthHandler{auth: authSvc}

	body := `{"email":"superadmin@league.local","password":"user1234"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewBufferString(body))
	rec := httptest.NewRecorder()
	h.Login(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("login status = %d, body = %s", rec.Code, rec.Body.String())
	}

	var loginResp map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &loginResp)
	token, _ := loginResp["access_token"].(string)

	meReq := httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
	meReq.Header.Set("Authorization", "Bearer "+token)
	meRec := httptest.NewRecorder()
	h.Me(meRec, meReq)
	if meRec.Code != http.StatusOK {
		t.Fatalf("me status = %d, body = %s", meRec.Code, meRec.Body.String())
	}
}

type authTestUserRepo struct {
	byEmail map[string]domain.User
	byID    map[int64]domain.User
}

func (r *authTestUserRepo) GetByEmail(_ context.Context, email string) (domain.User, error) {
	u, ok := r.byEmail[email]
	if !ok {
		return domain.User{}, repository.ErrNotFound
	}
	return u, nil
}

func (r *authTestUserRepo) GetByID(_ context.Context, id int64) (domain.User, error) {
	u, ok := r.byID[id]
	if !ok {
		return domain.User{}, repository.ErrNotFound
	}
	return u, nil
}

func mustBcryptHash(t *testing.T, password string) string {
	t.Helper()
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}
	return string(hash)
}