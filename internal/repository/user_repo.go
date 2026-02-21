package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/waves2k/docvault/internal/domain"
)

type UserRepo struct {
	// db   *sqlx.DB
	conn *pgx.Conn
}

func NewUserRepo(conn *pgx.Conn) *UserRepo {
	return &UserRepo{
		conn: conn,
	}
}

// Create
func (u *UserRepo) Create(ctx context.Context, user *domain.User) error {
	query := `
		INSERT INTO users (id, email, password_hash, role, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`
	_, err := u.conn.Exec(
		ctx,
		query,
		user.Id,
		user.Email,
		user.PasswordHash,
		user.Role,
		user.CreatedAt,
		user.UpdatedAt,
	)
	return err
}

// GetByEmail
func (u *UserRepo) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	query := `
		SELECT (id, email, password_hash, role, created_at, updated_at)
		FROM users
		WHERE email=$1
	`
	var user domain.User
	if err := u.conn.QueryRow(ctx, query, email).Scan(user); err != nil {
		return nil, err
	}
	return &user, nil
}

// GetById
func (u *UserRepo) GetById(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	query := `
		SELECT (id, email, password_hash, role, created_at, updated_at)
		FROM users
		WHERE id=$1
	`
	var user domain.User
	if err := u.conn.QueryRow(ctx, query, id).Scan(&user); err != nil {
		return nil, err
	}
	return &user, nil
}

// Delete
func (u *UserRepo) Delete(ctx context.Context, id uuid.UUID) error {
	query := `
		DELETE FROM users
		WHERE id = $1
		RETURNING id
	`
	_, err := u.conn.Exec(ctx, query, id)
	return err
}
