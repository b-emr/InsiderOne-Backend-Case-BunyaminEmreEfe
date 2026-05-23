package domain

// Team represents a league participant.
type Team struct {
	ID       int64
	Name     string
	Strength TeamStrength
}

// TeamStrength influences match simulation outcomes.
type TeamStrength struct {
	Attack  float64
	Defense float64
}
