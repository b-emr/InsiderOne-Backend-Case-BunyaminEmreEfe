package service

import "errors"

// ErrNoUnplayedWeeks is returned when every fixture has been played.
var ErrNoUnplayedWeeks = errors.New("no unplayed weeks remaining")
