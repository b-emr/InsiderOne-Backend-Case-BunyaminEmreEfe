package domain

const (
	MinTeamPower = 1
	MaxTeamPower = 100
)

// Team represents a league participant.
type Team struct {
	ID       int64
	Name     string
	Strength TeamStrength
}

// TeamStrength influences match simulation outcomes.
type TeamStrength struct {
	AttackPower  float64
	DefensePower float64
}

// ValidTeamPower reports whether a strength rating is within the allowed range.
func ValidTeamPower(value float64) bool {
	return value >= MinTeamPower && value <= MaxTeamPower
}
