package response

import (
	"testing"

	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/domain"
	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/service"
)

func TestLeagueStateFromAggregate_BeforeWeek4(t *testing.T) {
	resp := LeagueStateFromAggregate(service.LeagueAggregateState{
		CurrentWeek: 2,
		Standings:   []domain.Standing{},
		Predictions: nil,
	})

	if resp.Predictions.Available {
		t.Fatal("predictions should not be available")
	}
	if resp.Predictions.Message != predictionsUnavailableMessage {
		t.Fatalf("message = %q", resp.Predictions.Message)
	}
	if resp.Predictions.Items == nil || len(resp.Predictions.Items) != 0 {
		t.Fatalf("items = %+v", resp.Predictions.Items)
	}
}
