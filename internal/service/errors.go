package service

import "errors"

// ErrNoUnplayedWeeks is returned when every fixture has been played.
var ErrNoUnplayedWeeks = errors.New("no unplayed weeks remaining")

// ErrInvalidMatchID is returned when a match id is not positive.
var ErrInvalidMatchID = errors.New("match id must be positive")

// ErrInvalidGoals is returned when goal values are negative.
var ErrInvalidGoals = errors.New("goals must be non-negative")

// ErrPredictionsNotAvailable is returned before four weeks have been completed.
var ErrPredictionsNotAvailable = errors.New("predictions available only after week 4")
