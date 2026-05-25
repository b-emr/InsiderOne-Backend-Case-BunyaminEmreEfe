package response

import (
	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/domain"
	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/service"
)

// LoginUser is the safe user payload returned by auth endpoints.
type LoginUser struct {
	ID     int64        `json:"id"`
	Email  string       `json:"email"`
	Role   domain.Role  `json:"role"`
	TeamID *int64       `json:"team_id"`
}

// LoginResponse is returned by POST /api/v1/auth/login.
type LoginResponse struct {
	AccessToken string    `json:"access_token"`
	TokenType   string    `json:"token_type"`
	ExpiresIn   int64     `json:"expires_in"`
	User        LoginUser `json:"user"`
}

// LoginResponseFromResult maps a service login result to the HTTP response.
func LoginResponseFromResult(result service.LoginResult) LoginResponse {
	return LoginResponse{
		AccessToken: result.AccessToken,
		TokenType:   result.TokenType,
		ExpiresIn:   result.ExpiresIn,
		User:        LoginUserFromPublic(result.User),
	}
}

// LoginUserFromPublic maps domain user fields to the auth API user DTO.
func LoginUserFromPublic(user domain.UserPublic) LoginUser {
	return LoginUser{
		ID:     user.ID,
		Email:  user.Email,
		Role:   user.Role,
		TeamID: user.TeamID,
	}
}

// LoginUserFromDomain maps parsed token identity to the auth API user DTO.
func LoginUserFromDomain(user domain.User) LoginUser {
	return LoginUser{
		ID:     user.ID,
		Email:  user.Email,
		Role:   user.Role,
		TeamID: user.TeamID,
	}
}
