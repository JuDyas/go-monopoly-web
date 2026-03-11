package repository

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/JuDyas/go-monopoly-web/backend/internal/models"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type UserRepository struct {
	pool   *pgxpool.Pool
	logger *slog.Logger
}

// NewUserRepository - creates a new user repository
func NewUserRepository(pool *pgxpool.Pool, logger *slog.Logger) *UserRepository {
	return &UserRepository{
		pool:   pool,
		logger: logger,
	}
}

// Create - creates new user
func (r *UserRepository) Create(ctx context.Context, user *models.User) (int, error) {
	var id int
	query := `
    INSERT INTO users (username, email, password_hash)
    VALUES ($1, $2, $3)
    RETURNING id
    `

	err := r.pool.QueryRow(ctx, query, user.Username, user.Email, user.Password).Scan(&id)
	if err != nil {
		if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok && pgErr.Code == "23505" {
			if pgErr.ConstraintName == "users_email_unique_idx" {
				return 0, ErrUserEmailExists
			}

			if pgErr.ConstraintName == "users_username_unique_idx" {
				return 0, ErrUserUsernameExists
			}
		}

		r.logger.Error("database error on user creation",
			slog.Any("err", err),
			slog.String("username", user.Username),
			slog.String("email", user.Email),
		)
		return 0, fmt.Errorf("failed to create user: %w", err)
	}

	return id, nil
}

// GetByEmail - returns user by email
func (r *UserRepository) GetByEmail(ctx context.Context, email string) (models.User, error) {
	user, err := r.getUser(ctx, "email = $1", email)
	if err != nil {
		if errors.Is(err, ErrUserNotFound) {
			return models.User{}, ErrUserNotFound
		}

		r.logger.Error("database error on user by email",
			slog.Any("err", err),
			slog.String("email", email),
		)
		return models.User{}, err
	}

	return *user, nil
}

// GetByID - returns user by id
func (r *UserRepository) GetByID(ctx context.Context, id int) (models.User, error) {
	user, err := r.getUser(ctx, "id = $1", id)
	if err != nil {
		if errors.Is(err, ErrUserNotFound) {
			return models.User{}, ErrUserNotFound
		}

		r.logger.Error("database error on user by id",
			slog.Any("err", err),
			slog.Int("user_id", id),
		)
		return models.User{}, err
	}

	return *user, nil
}

// GetByUsername - returns user by username
func (r *UserRepository) GetByUsername(ctx context.Context, username string) (models.User, error) {
	user, err := r.getUser(ctx, "username = $1", username)
	if err != nil {
		if errors.Is(err, ErrUserNotFound) {
			return models.User{}, ErrUserNotFound
		}

		r.logger.Error("database error on user by username",
			slog.Any("err", err),
			slog.String("username", username),
		)
		return models.User{}, err
	}

	return *user, nil
}

// Update - updates user
func (r *UserRepository) Update(
	ctx context.Context,
	id int,
	username, email, password, avatar *string,
) error {
	var query = `
	UPDATE users
	SET 
	    username = COALESCE($1, username),
	    email = COALESCE($2, email),
	    password_hash = COALESCE($3, password_hash),
	    avatar_url = COALESCE($4, avatar_url)
	WHERE id = $5 AND deleted_at IS NULL
	`

	commandTag, err := r.pool.Exec(ctx, query, username, email, password, avatar, id)
	if err != nil {
		return fmt.Errorf("failed to update user: %w", err)
	}

	if commandTag.RowsAffected() == 0 {
		return ErrUserNotFound
	}

	return nil
}

// Delete - deletes user
func (r *UserRepository) Delete(ctx context.Context, id int) error {
	query := `
	UPDATE users
	SET deleted_at = NOW()
	WHERE id = $1 AND deleted_at IS NULL
	`

	commandTag, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete user: %w", err)
	}

	if commandTag.RowsAffected() == 0 {
		return ErrUserNotFound
	}

	return nil
}

// getUser - returns user by clause
func (r *UserRepository) getUser(ctx context.Context, whereClause string, args ...interface{}) (*models.User, error) {
	var user models.User
	query := fmt.Sprintf(`
    SELECT id, username, email, password_hash, avatar_url, played_games, wins, created_at, deleted_at
    FROM users
    WHERE %s AND deleted_at IS NULL
    `, whereClause)

	err := r.pool.QueryRow(ctx, query, args).Scan(
		&user.ID,
		&user.Username,
		&user.Email,
		&user.Password,
		&user.Avatar,
		&user.PlayedGames,
		&user.WonGames,
		&user.CreatedAt,
		&user.DeletedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrUserNotFound
		}

		r.logger.Error("database error on query user",
			"error", err,
			"where_clause", whereClause,
			"args", args,
		)
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	return &user, nil
}
