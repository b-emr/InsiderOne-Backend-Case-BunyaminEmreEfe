package postgres

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/domain"
	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/repository"
)

// LeagueRepository manages league state in PostgreSQL.
type LeagueRepository struct {
	db *sql.DB
}

// NewLeagueRepository returns a PostgreSQL-backed league repository.
func NewLeagueRepository(db *sql.DB) *LeagueRepository {
	return &LeagueRepository{db: db}
}

var _ repository.LeagueRepository = (*LeagueRepository)(nil)

const getLeagueStateSQL = `
SELECT current_week, completed_weeks, is_complete
FROM league_state
WHERE id = 1`

const saveLeagueStateSQL = `
UPDATE league_state
SET current_week = $1,
    completed_weeks = $2,
    is_complete = $3,
    updated_at = NOW()
WHERE id = 1`

const resetLeagueStateSQL = `
UPDATE league_state
SET current_week = 0,
    completed_weeks = 0,
    is_complete = FALSE,
    updated_at = NOW()
WHERE id = 1`

const countMatchesSQL = `SELECT COUNT(*) FROM matches`

const deleteMatchesSQL = `DELETE FROM matches`

const insertMatchSQL = `
INSERT INTO matches (week, home_team_id, away_team_id)
VALUES ($1, $2, $3)`

// GetState returns the singleton league state row.
func (r *LeagueRepository) GetState(ctx context.Context) (domain.LeagueState, error) {
	var state domain.LeagueState
	err := r.db.QueryRowContext(ctx, getLeagueStateSQL).Scan(
		&state.CurrentWeek,
		&state.CompletedWeeks,
		&state.IsComplete,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return domain.LeagueState{}, repository.ErrNotFound
		}
		return domain.LeagueState{}, fmt.Errorf("get league state: %w", err)
	}
	return state, nil
}

// SaveState updates the singleton league state row.
func (r *LeagueRepository) SaveState(ctx context.Context, state domain.LeagueState) error {
	res, err := r.db.ExecContext(ctx, saveLeagueStateSQL,
		state.CurrentWeek,
		state.CompletedWeeks,
		state.IsComplete,
	)
	if err != nil {
		return fmt.Errorf("save league state: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("save league state rows affected: %w", err)
	}
	if n == 0 {
		return repository.ErrNotFound
	}
	return nil
}

// SeedFixtures inserts a generated schedule when no matches exist yet.
func (r *LeagueRepository) SeedFixtures(ctx context.Context, teams []domain.Team, seed int64) error {
	var count int
	if err := r.db.QueryRowContext(ctx, countMatchesSQL).Scan(&count); err != nil {
		return fmt.Errorf("count matches: %w", err)
	}
	if count > 0 {
		return nil
	}
	return r.ReplaceFixtures(ctx, teams, seed)
}

// ReplaceFixtures deletes all fixtures and inserts a new valid 6-week schedule.
func (r *LeagueRepository) ReplaceFixtures(ctx context.Context, teams []domain.Team, seed int64) error {
	fixtures, err := domain.GenerateSchedule(teams, seed)
	if err != nil {
		return fmt.Errorf("generate schedule: %w", err)
	}
	if err := domain.ValidateSchedule(fixtures); err != nil {
		return fmt.Errorf("validate schedule: %w", err)
	}

	if _, err := r.db.ExecContext(ctx, deleteMatchesSQL); err != nil {
		return fmt.Errorf("delete fixtures: %w", err)
	}

	for _, fx := range fixtures {
		if _, err := r.db.ExecContext(ctx, insertMatchSQL, fx.Week, fx.HomeTeamID, fx.AwayTeamID); err != nil {
			return fmt.Errorf("insert fixture week %d: %w", fx.Week, err)
		}
	}
	return nil
}

// ResetLeagueState resets season progress to week 0 with no completed weeks.
func (r *LeagueRepository) ResetLeagueState(ctx context.Context) error {
	if _, err := r.db.ExecContext(ctx, resetLeagueStateSQL); err != nil {
		return fmt.Errorf("reset league state: %w", err)
	}
	return nil
}
