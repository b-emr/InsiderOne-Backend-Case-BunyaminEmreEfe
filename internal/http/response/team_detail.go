package response

import (
	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/domain"
	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/service"
)

// TeamDetailResponse is the payload for GET /api/v1/teams/{id}.
type TeamDetailResponse struct {
	ID       int64           `json:"id"`
	Name     string          `json:"name"`
	Attack   float64         `json:"attack"`
	Defense  float64         `json:"defense"`
	Standing domain.Standing `json:"standing"`
	Matches  []domain.Match  `json:"matches"`
}

// TeamDetailFromService maps a service model to the HTTP response.
func TeamDetailFromService(details service.TeamDetails) TeamDetailResponse {
	matches := details.Matches
	if matches == nil {
		matches = []domain.Match{}
	}
	return TeamDetailResponse{
		ID:       details.Team.ID,
		Name:     details.Team.Name,
		Attack:   details.Team.Strength.Attack,
		Defense:  details.Team.Strength.Defense,
		Standing: details.Standing,
		Matches:  matches,
	}
}
