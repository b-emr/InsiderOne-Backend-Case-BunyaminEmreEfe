package postgres

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/domain"
	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/repository"
)

// UserRepository loads users from PostgreSQL.
type UserRepository struct {
	db *sql.DB
}

// NewUserRepository returns a PostgreSQL-backed user repository.
func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

var _ repository.UserRepository = (*UserRepository)(nil)

const userColumns = `
	id, email, password_hash, role, team_id, created_at, updated_at`

const getUserByEmailSQL = `
SELECT` + userColumns + `
FROM users
WHERE email = $1`

const getUserByIDSQL = `
SELECT` + userColumns + `
FROM users
WHERE id = $1`

// GetByEmail returns a user by unique email address.
func (r *UserRepository) GetByEmail(ctx context.Context, email string) (domain.User, error) {
	row := r.db.QueryRowContext(ctx, getUserByEmailSQL, email)
	user, err := scanUser(row)
	if err != nil {
		if err == sql.ErrNoRows {
			return domain.User{}, repository.ErrNotFound
		}
		return domain.User{}, fmt.Errorf("get user by email: %w", err)
	}
	return user, nil
}

// GetByID returns a user by primary key.
func (r *UserRepository) GetByID(ctx context.Context, id int64) (domain.User, error) {
	row := r.db.QueryRowContext(ctx, getUserByIDSQL, id)
	user, err := scanUser(row)
	if err != nil {
		if err == sql.ErrNoRows {
			return domain.User{}, repository.ErrNotFound
		}
		return domain.User{}, fmt.Errorf("get user %d: %w", id, err)
	}
	return user, nil
}

type userScanner interface {
	Scan(dest ...any) error
}

func scanUser(row userScanner) (domain.User, error) {
	var (
		user   domain.User
		role   string
		teamID sql.NullInt64
	)
	if err := row.Scan(
		&user.ID,
		&user.Email,
		&user.PasswordHash,
		&role,
		&teamID,
		&user.CreatedAt,
		&user.UpdatedAt,
	); err != nil {
		return domain.User{}, err
	}
	user.Role = domain.Role(role)
	if teamID.Valid {
		id := teamID.Int64
		user.TeamID = &id
	}
	return user, nil
}
