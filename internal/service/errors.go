package service

import "errors"

// ErrNoUnplayedWeeks is returned when every fixture has been played.
var ErrNoUnplayedWeeks = errors.New("no unplayed weeks remaining")

// ErrInvalidMatchID is returned when a match id is not positive.
var ErrInvalidMatchID = errors.New("match id must be positive")

// ErrInvalidTeamID is returned when a team id is not positive.
var ErrInvalidTeamID = errors.New("team id must be positive")

// ErrInvalidAttackPower is returned when attack_power is outside the allowed range.
var ErrInvalidAttackPower = errors.New("attack_power must be between 1 and 100")

// ErrInvalidDefensePower is returned when defense_power is outside the allowed range.
var ErrInvalidDefensePower = errors.New("defense_power must be between 1 and 100")

// ErrUnsupportedTeamFields is returned when a team update includes non-editable fields.
var ErrUnsupportedTeamFields = errors.New("only attack_power and defense_power may be updated")

// ErrMissingTeamStrengthFields is returned when required strength fields are absent.
var ErrMissingTeamStrengthFields = errors.New("attack_power and defense_power are required")

// ErrInvalidGoals is returned when goal values are negative.
var ErrInvalidGoals = errors.New("goals must be non-negative")

// ErrLLMDisabled is returned when LLM_ENABLED is false.
var ErrLLMDisabled = errors.New("LLM feature is disabled")

// ErrLLMMessageRequired is returned when the user message is empty after trimming.
var ErrLLMMessageRequired = errors.New("message is required")

// ErrLLMMessageTooLong is returned when the user message exceeds the configured limit.
var ErrLLMMessageTooLong = errors.New("message exceeds maximum length")

// ErrLLMProviderFailed is returned when the LLM provider returns an error response.
var ErrLLMProviderFailed = errors.New("LLM provider request failed")

// ErrLLMProviderTimeout is returned when the LLM provider request times out.
var ErrLLMProviderTimeout = errors.New("LLM request timed out")
