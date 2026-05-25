package handler

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/http/bearer"
	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/http/response"
	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/service"
)

// AuthHandler exposes authentication endpoints.
type AuthHandler struct {
	auth service.AuthService
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// Login handles POST /api/v1/auth/login.
func (h AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	if h.auth == nil {
		response.Error(w, http.StatusServiceUnavailable, "auth service not configured")
		return
	}

	email, password, err := decodeLoginRequest(r.Body)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	result, err := h.auth.Login(r.Context(), email, password)
	if err != nil {
		if errors.Is(err, service.ErrInvalidCredentials) {
			response.Error(w, http.StatusUnauthorized, "invalid email or password")
			return
		}
		response.Error(w, http.StatusInternalServerError, "login failed")
		return
	}

	response.JSON(w, http.StatusOK, response.LoginResponseFromResult(result))
}

// Me handles GET /api/v1/auth/me.
func (h AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	if h.auth == nil {
		response.Error(w, http.StatusServiceUnavailable, "auth service not configured")
		return
	}

	token, err := bearer.Extract(r.Header.Get("Authorization"))
	if err != nil {
		response.Error(w, http.StatusUnauthorized, err.Error())
		return
	}

	user, err := h.auth.ParseToken(token)
	if err != nil {
		response.Error(w, http.StatusUnauthorized, "invalid or expired token")
		return
	}

	response.JSON(w, http.StatusOK, response.LoginUserFromDomain(user))
}

func decodeLoginRequest(body io.Reader) (string, string, error) {
	var req loginRequest
	dec := json.NewDecoder(body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		return "", "", errors.New("invalid JSON body")
	}
	if req.Email == "" || req.Password == "" {
		return "", "", errors.New("email and password are required")
	}
	return req.Email, req.Password, nil
}
