package llm

import (
	"strings"
	"testing"
)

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
		"championship predictions are available after week 4",
		"If the context does not contain enough data",
	} {
		if !strings.Contains(prompt.SystemInstruction, phrase) {
			t.Fatalf("system instruction missing %q", phrase)
		}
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
