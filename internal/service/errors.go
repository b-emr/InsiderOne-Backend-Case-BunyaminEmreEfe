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

// ErrPredictionsNotAvailable is returned before week 4 has been completed.
var ErrPredictionsNotAvailable = errors.New("predictions available only after week 4")
