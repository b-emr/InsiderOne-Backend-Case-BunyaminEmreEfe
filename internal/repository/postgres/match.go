package postgres

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/domain"
	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/repository"
)

// MatchRepository loads and updates matches from PostgreSQL.
type MatchRepository struct {
	db *sql.DB
}

// NewMatchRepository returns a PostgreSQL-backed match repository.
func NewMatchRepository(db *sql.DB) *MatchRepository {
	return &MatchRepository{db: db}
}

var _ repository.MatchRepository = (*MatchRepository)(nil)

const listMatchesSQL = `
SELECT
	m.id,
	m.week,
	m.home_team_id,
	m.away_team_id,
	m.home_goals,
	m.away_goals,
	m.status,
	ht.name,
	at.name
FROM matches m
JOIN teams ht ON ht.id = m.home_team_id
JOIN teams at ON at.id = m.away_team_id
ORDER BY m.week, m.id`

const listMatchesByWeekSQL = `
SELECT
	m.id,
	m.week,
	m.home_team_id,
	m.away_team_id,
	m.home_goals,
	m.away_goals,
	m.status,
	ht.name,
	at.name
FROM matches m
JOIN teams ht ON ht.id = m.home_team_id
JOIN teams at ON at.id = m.away_team_id
WHERE m.week = $1
ORDER BY m.id`

const getMatchByIDSQL = `
SELECT
	m.id,
	m.week,
	m.home_team_id,
	m.away_team_id,
	m.home_goals,
	m.away_goals,
	m.status,
	ht.name,
	at.name
FROM matches m
JOIN teams ht ON ht.id = m.home_team_id
JOIN teams at ON at.id = m.away_team_id
WHERE m.id = $1`

const updateMatchResultSQL = `
UPDATE matches m
SET home_goals = $1,
    away_goals = $2,
    status = 'played',
    played_at = NOW()
FROM teams ht, teams at
WHERE m.id = $3
  AND ht.id = m.home_team_id
  AND at.id = m.away_team_id
RETURNING
    m.id,
    m.week,
    m.home_team_id,
    m.away_team_id,
    m.home_goals,
    m.away_goals,
    m.status,
    ht.name,
    at.name`

const matchCountSQL = `SELECT COUNT(*) FROM matches`

const resetMatchesSQL = `
UPDATE matches
SET home_goals = NULL,
    away_goals = NULL,
    status = 'scheduled',
    played_at = NULL`

// List returns all matches (integration alias: ListMatches).
func (r *MatchRepository) List(ctx context.Context) ([]domain.Match, error) {
	return r.ListMatches(ctx)
}

// ListMatches returns all matches ordered by week and id.
func (r *MatchRepository) ListMatches(ctx context.Context) ([]domain.Match, error) {
	rows, err := r.db.QueryContext(ctx, listMatchesSQL)
	if err != nil {
		return nil, fmt.Errorf("list matches: %w", err)
	}
	defer rows.Close()
	return scanMatches(rows)
}

// ListByWeek returns matches for a single week (integration alias: ListMatchesByWeek).
func (r *MatchRepository) ListByWeek(ctx context.Context, week int) ([]domain.Match, error) {
	return r.ListMatchesByWeek(ctx, week)
}

// ListMatchesByWeek returns matches for a single week.
func (r *MatchRepository) ListMatchesByWeek(ctx context.Context, week int) ([]domain.Match, error) {
	rows, err := r.db.QueryContext(ctx, listMatchesByWeekSQL, week)
	if err != nil {
		return nil, fmt.Errorf("list matches week %d: %w", week, err)
	}
	defer rows.Close()
	return scanMatches(rows)
}

// GetByID returns a match by id (integration alias: GetMatchByID).
func (r *MatchRepository) GetByID(ctx context.Context, id int64) (domain.Match, error) {
	return r.GetMatchByID(ctx, id)
}

// GetMatchByID returns a match by id.
func (r *MatchRepository) GetMatchByID(ctx context.Context, id int64) (domain.Match, error) {
	row := r.db.QueryRowContext(ctx, getMatchByIDSQL, id)
	match, err := scanMatch(row)
	if err != nil {
		if err == sql.ErrNoRows {
			return domain.Match{}, repository.ErrNotFound
		}
		return domain.Match{}, fmt.Errorf("get match %d: %w", id, err)
	}
	return match, nil
}

// UpdateResult stores the final score for a match (integration alias: UpdateMatchResult).
func (r *MatchRepository) UpdateResult(ctx context.Context, id int64, score domain.Score) (domain.Match, error) {
	return r.UpdateMatchResult(ctx, id, score)
}

// UpdateMatchResult stores the final score for a match.
func (r *MatchRepository) UpdateMatchResult(ctx context.Context, id int64, score domain.Score) (domain.Match, error) {
	row := r.db.QueryRowContext(ctx, updateMatchResultSQL, score.HomeGoals, score.AwayGoals, id)
	match, err := scanMatch(row)
	if err != nil {
		if err == sql.ErrNoRows {
			return domain.Match{}, repository.ErrNotFound
		}
		return domain.Match{}, fmt.Errorf("update match %d: %w", id, err)
	}
	return match, nil
}

// Count returns the number of fixture rows.
func (r *MatchRepository) Count(ctx context.Context) (int, error) {
	var count int
	if err := r.db.QueryRowContext(ctx, matchCountSQL).Scan(&count); err != nil {
		return 0, fmt.Errorf("count matches: %w", err)
	}
	return count, nil
}

// ResetAll clears all match results.
func (r *MatchRepository) ResetAll(ctx context.Context) error {
	if _, err := r.db.ExecContext(ctx, resetMatchesSQL); err != nil {
		return fmt.Errorf("reset matches: %w", err)
	}
	return nil
}

type matchScanner interface {
	Scan(dest ...any) error
}

type matchRows interface {
	Next() bool
	Scan(dest ...any) error
	Err() error
}

func scanMatches(rows matchRows) ([]domain.Match, error) {
	var matches []domain.Match
	for rows.Next() {
		match, err := scanMatch(rows)
		if err != nil {
			return nil, err
		}
		matches = append(matches, match)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("scan matches rows: %w", err)
	}
	return matches, nil
}

func scanMatch(row matchScanner) (domain.Match, error) {
	var (
		match      domain.Match
		homeGoals  sql.NullInt32
		awayGoals  sql.NullInt32
		statusText string
	)
	if err := row.Scan(
		&match.ID,
		&match.Week,
		&match.HomeTeamID,
		&match.AwayTeamID,
		&homeGoals,
		&awayGoals,
		&statusText,
		&match.HomeTeamName,
		&match.AwayTeamName,
	); err != nil {
		return domain.Match{}, err
	}

	if homeGoals.Valid {
		v := int(homeGoals.Int32)
		match.HomeGoals = &v
	}
	if awayGoals.Valid {
		v := int(awayGoals.Int32)
		match.AwayGoals = &v
	}
	match.Status = domain.MatchStatus(statusText)
	return match, nil
}
