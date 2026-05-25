package service

import (
	"context"
	"errors"
	"testing"

	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/config"
	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/domain"
	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/llm"
)

func TestLLMService_Ask_Disabled(t *testing.T) {
	svc := NewLLMService(config.LLMConfig{Enabled: false}, llm.DisabledClient{}, nil)
	_, err := svc.Ask(context.Background(), "hello")
	if !errors.Is(err, ErrLLMDisabled) {
		t.Fatalf("err = %v, want ErrLLMDisabled", err)
	}
}

func TestLLMService_Ask_EmptyMessage(t *testing.T) {
	svc := newTestLLMService(t, &fakeLLMClient{})
	_, err := svc.Ask(context.Background(), "   ")
	if !errors.Is(err, ErrLLMMessageRequired) {
		t.Fatalf("err = %v, want ErrLLMMessageRequired", err)
	}
}

func TestLLMService_Ask_MessageTooLong(t *testing.T) {
	svc := NewLLMService(
		config.LLMConfig{Enabled: true, Provider: "gemini", MaxPromptChars: 5},
		&fakeLLMClient{answer: "ok"},
		llm.NewLeagueContextBuilder(&stubLeagueContextSource{}),
	)
	_, err := svc.Ask(context.Background(), "123456")
	if !errors.Is(err, ErrLLMMessageTooLong) {
		t.Fatalf("err = %v, want ErrLLMMessageTooLong", err)
	}
}

func TestLLMService_Ask_Success(t *testing.T) {
	source := &stubLeagueContextSource{
		state: domain.LeagueState{CurrentWeek: 4},
		teams: []domain.Team{{ID: 1, Name: "Arsenal", Strength: domain.TeamStrength{AttackPower: 80, DefensePower: 70}}},
		predictions: []domain.ChampionshipPrediction{
			{TeamID: 1, TeamName: "Arsenal", Percentage: 50},
		},
	}
	svc := NewLLMService(
		config.LLMConfig{Enabled: true, Provider: "gemini", Model: "gemini-2.5-flash", MaxPromptChars: 200},
		&fakeLLMClient{answer: "Arsenal leads the table."},
		llm.NewLeagueContextBuilder(source),
	)

	result, err := svc.Ask(context.Background(), "Who is leading?")
	if err != nil {
		t.Fatalf("Ask: %v", err)
	}
	if result.Answer != "Arsenal leads the table." {
		t.Fatalf("answer = %q", result.Answer)
	}
	if result.Provider != "gemini" {
		t.Fatalf("provider = %q", result.Provider)
	}
	if result.CurrentWeek != 4 {
		t.Fatalf("current_week = %d", result.CurrentWeek)
	}
	if !result.UsedPredictions {
		t.Fatal("expected used_predictions true")
	}
}

func TestLLMService_Ask_ProviderFailed(t *testing.T) {
	svc := newTestLLMService(t, &fakeLLMClient{err: llm.ErrProviderHTTP})
	_, err := svc.Ask(context.Background(), "hello")
	if !errors.Is(err, ErrLLMProviderFailed) {
		t.Fatalf("err = %v, want ErrLLMProviderFailed", err)
	}
}

func TestLLMService_Ask_ProviderTimeout(t *testing.T) {
	svc := newTestLLMService(t, &fakeLLMClient{err: llm.ErrTimeout})
	_, err := svc.Ask(context.Background(), "hello")
	if !errors.Is(err, ErrLLMProviderTimeout) {
		t.Fatalf("err = %v, want ErrLLMProviderTimeout", err)
	}
}

func newTestLLMService(t *testing.T, client llm.Client) *LLMServiceImpl {
	t.Helper()
	return NewLLMService(
		config.LLMConfig{Enabled: true, Provider: "gemini", MaxPromptChars: 100},
		client,
		llm.NewLeagueContextBuilder(&stubLeagueContextSource{}),
	)
}

type fakeLLMClient struct {
	answer string
	err    error
}

func (f *fakeLLMClient) Complete(context.Context, llm.Request) (llm.Response, error) {
	if f.err != nil {
		return llm.Response{}, f.err
	}
	return llm.Response{Answer: f.answer, Model: "gemini-2.5-flash"}, nil
}

type stubLeagueContextSource struct {
	state       domain.LeagueState
	teams       []domain.Team
	predictions []domain.ChampionshipPrediction
	err         error
}

func (s *stubLeagueContextSource) LeagueState(context.Context) (domain.LeagueState, error) {
	if s.state.CurrentWeek == 0 && s.state.IsComplete == false {
		s.state.CurrentWeek = 2
	}
	return s.state, s.err
}

func (s *stubLeagueContextSource) Standings(context.Context) ([]domain.Standing, error) {
	return nil, s.err
}

func (s *stubLeagueContextSource) Teams(context.Context) ([]domain.Team, error) {
	if len(s.teams) == 0 {
		return []domain.Team{{ID: 1, Name: "Arsenal"}}, s.err
	}
	return s.teams, s.err
}

func (s *stubLeagueContextSource) Matches(context.Context) ([]domain.Match, error) {
	return nil, s.err
}

func (s *stubLeagueContextSource) MatchesByWeek(context.Context, int) ([]domain.Match, error) {
	return nil, s.err
}

func (s *stubLeagueContextSource) ChampionshipPredictions(context.Context) ([]domain.ChampionshipPrediction, error) {
	return s.predictions, s.err
}

var _ llm.LeagueContextSource = (*stubLeagueContextSource)(nil)
