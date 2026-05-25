package llm

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/domain"
)

type stubLeagueContextSource struct {
	state          domain.LeagueState
	standings      []domain.Standing
	teams          []domain.Team
	matches        []domain.Match
	matchesByWeek  map[int][]domain.Match
	predictions    []domain.ChampionshipPrediction
	predictionsErr error
}

func (s *stubLeagueContextSource) LeagueState(context.Context) (domain.LeagueState, error) {
	return s.state, nil
}

func (s *stubLeagueContextSource) Standings(context.Context) ([]domain.Standing, error) {
	return s.standings, nil
}

func (s *stubLeagueContextSource) Teams(context.Context) ([]domain.Team, error) {
	return s.teams, nil
}

func (s *stubLeagueContextSource) Matches(context.Context) ([]domain.Match, error) {
	return s.matches, nil
}

func (s *stubLeagueContextSource) MatchesByWeek(_ context.Context, week int) ([]domain.Match, error) {
	if s.matchesByWeek == nil {
		return nil, nil
	}
	return s.matchesByWeek[week], nil
}

func (s *stubLeagueContextSource) ChampionshipPredictions(context.Context) ([]domain.ChampionshipPrediction, error) {
	if s.predictionsErr != nil {
		return nil, s.predictionsErr
	}
	return s.predictions, nil
}

func testTeamsForContext() []domain.Team {
	return []domain.Team{
		{ID: 1, Name: "Arsenal", Strength: domain.TeamStrength{AttackPower: 80, DefensePower: 73}},
		{ID: 2, Name: "Chelsea", Strength: domain.TeamStrength{AttackPower: 75, DefensePower: 75}},
	}
}

func hg(g int) *int { return &g }

func TestLeagueContextBuilder_IncludesTeamsAndStrength(t *testing.T) {
	builder := NewLeagueContextBuilder(&stubLeagueContextSource{
		state:     domain.LeagueState{CurrentWeek: 1},
		standings: []domain.Standing{{TeamID: 1, TeamName: "Arsenal", Rank: 1, Points: 3}},
		teams:     testTeamsForContext(),
		matches:   []domain.Match{},
	})

	ctx, err := builder.Build(context.Background())
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	if len(ctx.Teams) != 2 {
		t.Fatalf("teams len = %d", len(ctx.Teams))
	}
	if ctx.Teams[0].AttackPower != 80 || ctx.Teams[0].DefensePower != 73 {
		t.Fatalf("team strength = %+v", ctx.Teams[0])
	}
}

func TestLeagueContextBuilder_IncludesRemainingFixtures(t *testing.T) {
	builder := NewLeagueContextBuilder(&stubLeagueContextSource{
		state: domain.LeagueState{CurrentWeek: 1},
		teams: testTeamsForContext(),
		matches: []domain.Match{
			{ID: 1, Week: 1, HomeTeamID: 1, AwayTeamID: 2, Status: domain.MatchStatusPlayed, HomeGoals: hg(2), AwayGoals: hg(1)},
			{ID: 2, Week: 2, HomeTeamID: 1, AwayTeamID: 2, Status: domain.MatchStatusScheduled},
			{ID: 3, Week: 3, HomeTeamID: 2, AwayTeamID: 1, Status: domain.MatchStatusScheduled},
		},
		matchesByWeek: map[int][]domain.Match{
			1: {{ID: 1, Week: 1, HomeTeamID: 1, AwayTeamID: 2, Status: domain.MatchStatusPlayed, HomeGoals: hg(2), AwayGoals: hg(1)}},
		},
	})

	ctx, err := builder.Build(context.Background())
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	if len(ctx.PlayedMatches) != 1 {
		t.Fatalf("played = %d", len(ctx.PlayedMatches))
	}
	if len(ctx.RemainingFixtures) != 2 {
		t.Fatalf("remaining = %d", len(ctx.RemainingFixtures))
	}
}

func TestLeagueContextBuilder_PredictionsFromWeek4(t *testing.T) {
	builder := NewLeagueContextBuilder(&stubLeagueContextSource{
		state: domain.LeagueState{CurrentWeek: 4},
		teams: testTeamsForContext(),
		predictions: []domain.ChampionshipPrediction{
			{TeamID: 1, TeamName: "Arsenal", Percentage: 55.5},
			{TeamID: 2, TeamName: "Chelsea", Percentage: 44.5},
		},
	})

	ctx, err := builder.Build(context.Background())
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	if !ctx.PredictionsAvailable {
		t.Fatal("expected predictions available at week 4")
	}
	if len(ctx.Predictions) != 2 {
		t.Fatalf("predictions len = %d", len(ctx.Predictions))
	}
}

func TestLeagueContextBuilder_BeforeWeek4_IncludesDataForAnalyticalEstimates(t *testing.T) {
	builder := NewLeagueContextBuilder(&stubLeagueContextSource{
		state: domain.LeagueState{CurrentWeek: 3},
		standings: []domain.Standing{
			{TeamID: 1, TeamName: "Arsenal", Rank: 1, Points: 7},
			{TeamID: 2, TeamName: "Chelsea", Rank: 2, Points: 6},
		},
		teams: testTeamsForContext(),
		matches: []domain.Match{
			{ID: 1, Week: 1, HomeTeamID: 1, AwayTeamID: 2, Status: domain.MatchStatusPlayed, HomeGoals: hg(2), AwayGoals: hg(1)},
			{ID: 2, Week: 4, HomeTeamID: 1, AwayTeamID: 2, Status: domain.MatchStatusScheduled},
		},
		matchesByWeek: map[int][]domain.Match{
			3: {{ID: 10, Week: 3, HomeTeamID: 1, AwayTeamID: 2, Status: domain.MatchStatusScheduled}},
		},
		predictions: []domain.ChampionshipPrediction{
			{TeamID: 1, TeamName: "Arsenal", Percentage: 99},
		},
	})

	ctx, err := builder.Build(context.Background())
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	if ctx.CurrentWeek != 3 {
		t.Fatalf("current_week = %d", ctx.CurrentWeek)
	}
	if len(ctx.Standings) != 2 {
		t.Fatalf("standings len = %d", len(ctx.Standings))
	}
	if len(ctx.Teams) != 2 || ctx.Teams[0].AttackPower == 0 {
		t.Fatalf("teams = %+v", ctx.Teams)
	}
	if len(ctx.PlayedMatches) != 1 {
		t.Fatalf("played = %d", len(ctx.PlayedMatches))
	}
	if len(ctx.RemainingFixtures) != 1 {
		t.Fatalf("remaining = %d", len(ctx.RemainingFixtures))
	}
	if len(ctx.CurrentWeekMatches) != 1 {
		t.Fatalf("current week matches = %d", len(ctx.CurrentWeekMatches))
	}
	if ctx.PredictionsAvailable || len(ctx.Predictions) != 0 {
		t.Fatalf("predictions should be omitted before week 4: available=%v len=%d",
			ctx.PredictionsAvailable, len(ctx.Predictions))
	}
}

func TestLeagueContextBuilder_NoPredictionsBeforeWeek4(t *testing.T) {
	builder := NewLeagueContextBuilder(&stubLeagueContextSource{
		state: domain.LeagueState{CurrentWeek: 3},
		teams: testTeamsForContext(),
		predictions: []domain.ChampionshipPrediction{
			{TeamID: 1, TeamName: "Arsenal", Percentage: 100},
		},
	})

	ctx, err := builder.Build(context.Background())
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	if ctx.PredictionsAvailable {
		t.Fatal("predictions should not be available before week 4")
	}
	if len(ctx.Predictions) != 0 {
		t.Fatalf("predictions = %+v", ctx.Predictions)
	}
}

func TestLeagueContextBuilder_JSONExcludesSensitiveFields(t *testing.T) {
	builder := NewLeagueContextBuilder(&stubLeagueContextSource{
		state: domain.LeagueState{CurrentWeek: 2},
		teams: testTeamsForContext(),
	})

	ctx, err := builder.Build(context.Background())
	if err != nil {
		t.Fatalf("Build: %v", err)
	}

	raw, err := ctx.JSON()
	if err != nil {
		t.Fatalf("JSON: %v", err)
	}
	lower := strings.ToLower(string(raw))
	for _, forbidden := range []string{
		"password", "password_hash", "token", "access_token", "jwt",
		"authorization", "email", "user", "secret", "api_key",
	} {
		if strings.Contains(lower, forbidden) {
			t.Fatalf("JSON must not contain %q: %s", forbidden, string(raw))
		}
	}

	var decoded map[string]any
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if _, ok := decoded["current_week"]; !ok {
		t.Fatalf("missing current_week in %s", string(raw))
	}
}

func TestLeagueContextBuilder_PredictionsUnavailableErrorIgnored(t *testing.T) {
	builder := NewLeagueContextBuilder(&stubLeagueContextSource{
		state:          domain.LeagueState{CurrentWeek: 4},
		teams:          testTeamsForContext(),
		predictionsErr: domain.ErrPredictionsNotAvailable,
	})

	ctx, err := builder.Build(context.Background())
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	if !ctx.PredictionsAvailable || len(ctx.Predictions) != 0 {
		t.Fatalf("predictions = available %v len %d", ctx.PredictionsAvailable, len(ctx.Predictions))
	}
}
