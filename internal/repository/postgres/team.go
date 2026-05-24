package postgres

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/domain"
	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/repository"
)

// TeamRepository loads teams from PostgreSQL.
type TeamRepository struct {
	db *sql.DB
}

// NewTeamRepository returns a PostgreSQL-backed team repository.
func NewTeamRepository(db *sql.DB) *TeamRepository {
	return &TeamRepository{db: db}
}

var _ repository.TeamRepository = (*TeamRepository)(nil)

const listTeamsSQL = `
SELECT id, name, attack_power, defense_power
FROM teams
ORDER BY id`

// List returns all teams (integration alias: ListTeams).
func (r *TeamRepository) List(ctx context.Context) ([]domain.Team, error) {
	return r.ListTeams(ctx)
}

// ListTeams returns all teams ordered by id.
func (r *TeamRepository) ListTeams(ctx context.Context) ([]domain.Team, error) {
	rows, err := r.db.QueryContext(ctx, listTeamsSQL)
	if err != nil {
		return nil, fmt.Errorf("list teams: %w", err)
	}
	defer rows.Close()

	var teams []domain.Team
	for rows.Next() {
		team, err := scanTeam(rows)
		if err != nil {
			return nil, err
		}
		teams = append(teams, team)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list teams rows: %w", err)
	}
	return teams, nil
}

const getTeamByIDSQL = `
SELECT id, name, attack_power, defense_power
FROM teams
WHERE id = $1`

const updateTeamStrengthSQL = `
UPDATE teams
SET attack_power = $1,
    defense_power = $2,
    updated_at = NOW()
WHERE id = $3
RETURNING id, name, attack_power, defense_power`

// GetByID returns a single team by id.
func (r *TeamRepository) GetByID(ctx context.Context, id int64) (domain.Team, error) {
	row := r.db.QueryRowContext(ctx, getTeamByIDSQL, id)
	team, err := scanTeam(row)
	if err != nil {
		if err == sql.ErrNoRows {
			return domain.Team{}, repository.ErrNotFound
		}
		return domain.Team{}, fmt.Errorf("get team %d: %w", id, err)
	}
	return team, nil
}

// UpdateStrength persists editable team strength ratings.
func (r *TeamRepository) UpdateStrength(
	ctx context.Context,
	id int64,
	attackPower, defensePower float64,
) (domain.Team, error) {
	row := r.db.QueryRowContext(ctx, updateTeamStrengthSQL, attackPower, defensePower, id)
	team, err := scanTeam(row)
	if err != nil {
		if err == sql.ErrNoRows {
			return domain.Team{}, repository.ErrNotFound
		}
		return domain.Team{}, fmt.Errorf("update team %d strength: %w", id, err)
	}
	return team, nil
}

type teamScanner interface {
	Scan(dest ...any) error
}

func scanTeam(row teamScanner) (domain.Team, error) {
	var team domain.Team
	if err := row.Scan(
		&team.ID,
		&team.Name,
		&team.Strength.AttackPower,
		&team.Strength.DefensePower,
	); err != nil {
		return domain.Team{}, err
	}
	return team, nil
}
