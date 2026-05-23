package service

import "errors"

// ErrNoUnplayedWeeks is returned when every fixture has been played.
var ErrNoUnplayedWeeks = errors.New("no unplayed weeks remaining")

// ErrInvalidMatchID is returned when a match id is not positive.
var ErrInvalidMatchID = errors.New("match id must be positive")

// ErrInvalidGoals is returned when goal values are negative.
var ErrInvalidGoals = errors.New("goals must be non-negative")

// ErrPredictionsNotAvailable is returned before the full 6-week schedule is complete.
var ErrPredictionsNotAvailable = errors.New("predictions available only after week 6")
