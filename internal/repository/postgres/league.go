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
SET current_week = 1,
    completed_weeks = 0,
    is_complete = FALSE,
    updated_at = NOW()
WHERE id = 1`

const countMatchesSQL = `SELECT COUNT(*) FROM matches`

const insertMatchSQL = `
INSERT INTO matches (week, home_team_id, away_team_id)
VALUES ($1, $2, $3)`

// fixture pairs: home and away team names per week (double round-robin, 12 matches).
var defaultFixtures = []struct {
	week       int
	home, away string
}{
	{1, "Arsenal", "Chelsea"},
	{1, "Liverpool", "Manchester City"},
	{1, "Arsenal", "Liverpool"},
	{2, "Manchester City", "Chelsea"},
	{2, "Arsenal", "Manchester City"},
	{2, "Chelsea", "Liverpool"},
	{3, "Liverpool", "Arsenal"},
	{3, "Manchester City", "Arsenal"},
	{3, "Manchester City", "Liverpool"},
	{4, "Chelsea", "Arsenal"},
	{4, "Manchester City", "Chelsea"},
	{4, "Liverpool", "Chelsea"},
}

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

// SeedFixtures inserts scheduled matches when the table is empty.
func (r *LeagueRepository) SeedFixtures(ctx context.Context, _ []domain.Team) error {
	var count int
	if err := r.db.QueryRowContext(ctx, countMatchesSQL).Scan(&count); err != nil {
		return fmt.Errorf("count matches: %w", err)
	}
	if count > 0 {
		return nil
	}

	teamIDs, err := r.teamIDsByName(ctx)
	if err != nil {
		return err
	}

	for _, fx := range defaultFixtures {
		homeID, ok := teamIDs[fx.home]
		if !ok {
			return fmt.Errorf("seed fixtures: unknown home team %q", fx.home)
		}
		awayID, ok := teamIDs[fx.away]
		if !ok {
			return fmt.Errorf("seed fixtures: unknown away team %q", fx.away)
		}
		if _, err := r.db.ExecContext(ctx, insertMatchSQL, fx.week, homeID, awayID); err != nil {
			return fmt.Errorf("insert fixture week %d %s vs %s: %w", fx.week, fx.home, fx.away, err)
		}
	}
	return nil
}

// ResetLeagueState resets season progress to week 1 with no completed weeks.
func (r *LeagueRepository) ResetLeagueState(ctx context.Context) error {
	if _, err := r.db.ExecContext(ctx, resetLeagueStateSQL); err != nil {
		return fmt.Errorf("reset league state: %w", err)
	}
	return nil
}

func (r *LeagueRepository) teamIDsByName(ctx context.Context) (map[string]int64, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, name FROM teams`)
	if err != nil {
		return nil, fmt.Errorf("list team ids: %w", err)
	}
	defer rows.Close()

	ids := make(map[string]int64)
	for rows.Next() {
		var id int64
		var name string
		if err := rows.Scan(&id, &name); err != nil {
			return nil, fmt.Errorf("scan team id: %w", err)
		}
		ids[name] = id
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list team ids rows: %w", err)
	}
	return ids, nil
}
