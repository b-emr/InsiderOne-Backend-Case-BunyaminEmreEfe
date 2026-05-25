package llm

import (
	"strings"
	"testing"
)

func intPtr(v int) *int {
	return &v
}

func sampleLeagueContext() LeagueContext {
	return LeagueContext{
		CurrentWeek: 4,
		IsFinished:  false,
		Standings: []StandingEntry{
			{TeamID: 1, TeamName: "Arsenal", Rank: 1, Points: 9},
		},
		Teams: []TeamEntry{
			{ID: 1, Name: "Arsenal", AttackPower: 80, DefensePower: 73},
		},
		PredictionsAvailable: true,
		Predictions: []PredictionEntry{
			{TeamID: 1, TeamName: "Arsenal", Percentage: 60},
		},
	}
}

func earlyLeagueContext() LeagueContext {
	return LeagueContext{
		CurrentWeek: 3,
		Standings: []StandingEntry{
			{TeamID: 1, TeamName: "Arsenal", Rank: 1, Points: 7, Played: 3, Won: 2, Drawn: 1},
			{TeamID: 2, TeamName: "Chelsea", Rank: 2, Points: 6, Played: 3, Won: 2, Lost: 1},
		},
		Teams: []TeamEntry{
			{ID: 1, Name: "Arsenal", AttackPower: 80, DefensePower: 73},
			{ID: 2, Name: "Chelsea", AttackPower: 75, DefensePower: 75},
		},
		PlayedMatches: []MatchEntry{
			{ID: 1, Week: 1, HomeTeamID: 1, AwayTeamID: 2, HomeTeamName: "Arsenal", AwayTeamName: "Chelsea", Status: "played", HomeGoals: intPtr(2), AwayGoals: intPtr(1)},
		},
		RemainingFixtures: []MatchEntry{
			{ID: 2, Week: 4, HomeTeamID: 1, AwayTeamID: 2, HomeTeamName: "Arsenal", AwayTeamName: "Chelsea", Status: "scheduled"},
		},
		PredictionsAvailable: false,
		Predictions:          nil,
	}
}

func TestPromptBuilder_IncludesStructuredContext(t *testing.T) {
	b := NewPromptBuilder(500)
	prompt, err := b.Build(sampleLeagueContext(), "Who leads the table?")
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	if !strings.Contains(prompt.LeagueContextJSON, `"current_week":4`) {
		t.Fatalf("context JSON missing current_week: %s", prompt.LeagueContextJSON)
	}
	if !strings.Contains(prompt.LeagueContextJSON, `"team_name":"Arsenal"`) {
		t.Fatalf("context JSON missing team: %s", prompt.LeagueContextJSON)
	}
	if !strings.Contains(prompt.UserPromptBlock(), "League context (JSON):") {
		t.Fatal("user block should label context JSON")
	}
}

func TestPromptBuilder_IncludesUserQuestion(t *testing.T) {
	question := "Why is Liverpool struggling this week?"
	b := NewPromptBuilder(500)
	prompt, err := b.Build(sampleLeagueContext(), question)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	if prompt.UserMessage != question {
		t.Fatalf("UserMessage = %q", prompt.UserMessage)
	}
	if !strings.Contains(prompt.UserPromptBlock(), question) {
		t.Fatal("user block missing question")
	}
	if !strings.Contains(prompt.UserPromptBlock(), "User question:") {
		t.Fatal("user block should label question separately")
	}
}

func TestPromptBuilder_IncludesSystemSafetyInstructions(t *testing.T) {
	b := NewPromptBuilder(500)
	prompt, err := b.Build(sampleLeagueContext(), "Title chances?")
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	for _, phrase := range []string{
		"football league analyst",
		"Answer only using the provided league context",
		"Do not invent teams",
		"Official backend championship probabilities",
		"If the context does not contain enough data",
	} {
		if !strings.Contains(prompt.SystemInstruction, phrase) {
			t.Fatalf("system instruction missing %q", phrase)
		}
	}
}

func TestPromptBuilder_BeforeWeek4_AllowsAnalyticalChampionshipEstimates(t *testing.T) {
	b := NewPromptBuilder(500)
	prompt, err := b.Build(earlyLeagueContext(), "What is Arsenal's championship probability?")
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	sys := prompt.SystemInstruction
	for _, phrase := range []string{
		"do not refuse championship probability questions",
		"analytical LLM estimate",
		"standings",
		"attack_power",
		"defense_power",
		"remaining_fixtures",
	} {
		if !strings.Contains(sys, phrase) {
			t.Fatalf("system instruction missing %q", phrase)
		}
	}
	if !strings.Contains(prompt.LeagueContextJSON, `"predictions_available":false`) {
		t.Fatalf("context should mark predictions unavailable: %s", prompt.LeagueContextJSON)
	}
	if strings.Contains(prompt.LeagueContextJSON, `"predictions":[`) {
		t.Fatalf("context should not include predictions array before week 4: %s", prompt.LeagueContextJSON)
	}
}

func TestPromptBuilder_BeforeWeek4_DoesNotInstructRefusal(t *testing.T) {
	b := NewPromptBuilder(500)
	prompt, err := b.Build(earlyLeagueContext(), "Title odds for Chelsea?")
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	refusalPhrases := []string{
		"explain that championship predictions are available after week 4",
		"not available before week 4",
		"only available after week 4 has been played",
		"predictions are available after week 4 has been played",
	}
	lower := strings.ToLower(prompt.SystemInstruction)
	for _, phrase := range refusalPhrases {
		if strings.Contains(lower, strings.ToLower(phrase)) {
			t.Fatalf("system instruction should not refuse pre-week-4 estimates; found %q", phrase)
		}
	}
}

func TestPromptBuilder_DistinguishesOfficialPredictionsFromEstimates(t *testing.T) {
	b := NewPromptBuilder(500)

	early, err := b.Build(earlyLeagueContext(), "Who wins the league?")
	if err != nil {
		t.Fatalf("Build early: %v", err)
	}
	if !strings.Contains(early.SystemInstruction, "LLM analytical estimate") {
		t.Fatal("early prompt should require LLM estimate labeling")
	}
	if !strings.Contains(early.SystemInstruction, "not an official backend prediction") {
		t.Fatal("early prompt should distinguish from official backend predictions")
	}

	late, err := b.Build(sampleLeagueContext(), "Who wins the league?")
	if err != nil {
		t.Fatalf("Build late: %v", err)
	}
	if !strings.Contains(late.SystemInstruction, "predictions array is present") {
		t.Fatal("late prompt should allow citing official predictions")
	}
	if !strings.Contains(late.SystemInstruction, "should not present them as your own estimate") {
		t.Fatal("late prompt should not relabel official predictions as LLM estimates")
	}
}

func TestPromptBuilder_ExcludesSensitiveFields(t *testing.T) {
	b := NewPromptBuilder(500)
	prompt, err := b.Build(sampleLeagueContext(), "Summarize the league")
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	full := strings.ToLower(prompt.FullText())
	for _, forbidden := range []string{
		"password", "password_hash", "access_token", "jwt", "authorization",
		"api_key", "secret", "bearer",
	} {
		if strings.Contains(full, forbidden) {
			t.Fatalf("prompt must not contain %q", forbidden)
		}
	}
}

func TestPromptBuilder_EmptyUserMessage(t *testing.T) {
	b := NewPromptBuilder(100)
	_, err := b.Build(sampleLeagueContext(), "   ")
	if err == nil || !strings.Contains(err.Error(), "user message") {
		t.Fatalf("err = %v", err)
	}
}

func TestPromptBuilder_TruncatesLongUserMessage(t *testing.T) {
	b := NewPromptBuilder(10)
	long := strings.Repeat("a", 50)
	prompt, err := b.Build(sampleLeagueContext(), long)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	if len([]rune(prompt.UserMessage)) != 10 {
		t.Fatalf("UserMessage runes = %d", len([]rune(prompt.UserMessage)))
	}
}

func TestPromptBuilder_UserMessageSeparateFromContextJSON(t *testing.T) {
	b := NewPromptBuilder(500)
	prompt, err := b.Build(sampleLeagueContext(), "Who is top?")
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	idxContext := strings.Index(prompt.UserPromptBlock(), prompt.LeagueContextJSON)
	idxQuestion := strings.Index(prompt.UserPromptBlock(), "User question:")
	if idxContext < 0 || idxQuestion < 0 || idxQuestion <= idxContext {
		t.Fatal("expected context JSON before user question section")
	}
}
