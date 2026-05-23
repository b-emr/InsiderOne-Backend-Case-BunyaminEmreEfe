package response

import (
	"encoding/json"
	"testing"

	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/domain"
	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/service"
)

func TestLeagueStateFromAggregate_IncludesTeamIDInStandings(t *testing.T) {
	resp := LeagueStateFromAggregate(service.LeagueAggregateState{
		Standings: []domain.Standing{
			{TeamID: 2, TeamName: "Chelsea", Rank: 1, Points: 6},
		},
	})

	data, err := json.Marshal(resp)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	var decoded map[string]any
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	rows, ok := decoded["standings"].([]any)
	if !ok || len(rows) != 1 {
		t.Fatalf("standings = %+v", decoded["standings"])
	}
	row, ok := rows[0].(map[string]any)
	if !ok || row["team_id"] != float64(2) {
		t.Fatalf("row = %+v", rows[0])
	}
}
