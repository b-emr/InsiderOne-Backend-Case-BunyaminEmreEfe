package service

import (
	"context"

	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/domain"
)

// PredictionService estimates championship outcomes after week 4.
type PredictionService interface {
	Championship(ctx context.Context) ([]domain.ChampionshipPrediction, error)
}
