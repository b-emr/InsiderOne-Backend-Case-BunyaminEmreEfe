package llm

import (
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"
)

// ErrEmptyUserMessage is returned when the user prompt is blank.
var ErrEmptyUserMessage = errors.New("user message is required")

const defaultMaxContextBytes = 48 * 1024

// systemInstructionText guides the model; kept separate from league data and user questions.
const systemInstructionText = `You are a football league analyst for this simulated league.

Rules:
- Answer only using the provided league context JSON and the user's question.
- Do not invent teams, matches, results, or statistics that are not in the context.
- Keep answers concise and useful.
- If the context does not contain enough data to answer, say so plainly.

Championship probabilities:
- Official backend championship probabilities appear in the context only when predictions_available is true (from week 4 onward, in the predictions array).
- When predictions_available is false (before week 4), do not refuse championship probability questions. Instead, provide an analytical LLM estimate using current_week, standings, played_matches, remaining_fixtures, teams (attack_power, defense_power), current_week_matches, and any other stats in the context.
- Before week 4, clearly label any percentage or probability as an LLM analytical estimate, not an official backend prediction.
- When predictions_available is true and the predictions array is present, you may cite those official backend percentages and should not present them as your own estimate.
- Do not claim an answer is an official backend probability unless predictions_available is true and the predictions array supports it.`

// BuiltPrompt separates system instructions, league context, and the user question for the provider.
type BuiltPrompt struct {
	SystemInstruction string
	LeagueContextJSON string
	UserMessage       string
}

// PromptBuilder assembles provider prompts from league context and user input.
type PromptBuilder struct {
	maxUserMessageRunes int
	maxContextBytes     int
}

// NewPromptBuilder constructs a builder with size limits (0 uses defaults).
func NewPromptBuilder(maxUserMessageChars int) *PromptBuilder {
	if maxUserMessageChars <= 0 {
		maxUserMessageChars = 1000
	}
	return &PromptBuilder{
		maxUserMessageRunes: maxUserMessageChars,
		maxContextBytes:     defaultMaxContextBytes,
	}
}

// Build creates a prompt bundle without secrets or auth fields.
func (b *PromptBuilder) Build(league LeagueContext, userMessage string) (BuiltPrompt, error) {
	trimmed := strings.TrimSpace(userMessage)
	if trimmed == "" {
		return BuiltPrompt{}, ErrEmptyUserMessage
	}

	trimmed = truncateRunes(trimmed, b.maxUserMessageRunes)

	contextJSON, err := compactLeagueContextJSON(league, b.maxContextBytes)
	if err != nil {
		return BuiltPrompt{}, err
	}

	return BuiltPrompt{
		SystemInstruction: systemInstructionText,
		LeagueContextJSON: contextJSON,
		UserMessage:       trimmed,
	}, nil
}

// UserPromptBlock returns the user-role content combining context and question (no system text).
func (p BuiltPrompt) UserPromptBlock() string {
	return fmt.Sprintf(
		"League context (JSON):\n%s\n\nUser question:\n%s",
		p.LeagueContextJSON,
		p.UserMessage,
	)
}

// FullText returns all parts concatenated for tests and debugging (never log in production with secrets).
func (p BuiltPrompt) FullText() string {
	return p.SystemInstruction + "\n\n---\n\n" + p.UserPromptBlock()
}

func compactLeagueContextJSON(league LeagueContext, maxBytes int) (string, error) {
	if maxBytes <= 0 {
		maxBytes = defaultMaxContextBytes
	}

	raw, err := league.JSON()
	if err != nil {
		return "", fmt.Errorf("marshal league context: %w", err)
	}
	if len(raw) <= maxBytes {
		return string(raw), nil
	}

	trimmed := league
	trimmed.PlayedMatches = trimMatchList(trimmed.PlayedMatches, maxBytes/4)
	trimmed.RemainingFixtures = trimMatchList(trimmed.RemainingFixtures, maxBytes/4)

	raw, err = trimmed.JSON()
	if err != nil {
		return "", fmt.Errorf("marshal trimmed league context: %w", err)
	}
	if len(raw) > maxBytes {
		return "", fmt.Errorf("league context exceeds %d bytes after trimming", maxBytes)
	}
	return string(raw), nil
}

func trimMatchList(matches []MatchEntry, maxItems int) []MatchEntry {
	if maxItems <= 0 || len(matches) <= maxItems {
		return matches
	}
	start := len(matches) - maxItems
	out := make([]MatchEntry, maxItems)
	copy(out, matches[start:])
	return out
}

func truncateRunes(s string, maxRunes int) string {
	if maxRunes <= 0 || utf8.RuneCountInString(s) <= maxRunes {
		return s
	}
	runes := []rune(s)
	return string(runes[:maxRunes])
}
