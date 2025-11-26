package repository

import (
	"context"
	"database/sql"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/pkg/errors"

	"user/pkg/domain/model"
)

type userRepository struct {
	db *sqlx.DB
}

func NewUserRepository(db *sqlx.DB) model.UserRepository {
	return &userRepository{db: db}
}

func (r *userRepository) NextID() (uuid.UUID, error) {
	return uuid.NewV7()
}

func (r *userRepository) Store(ctx context.Context, user *model.User) error {
	query := `
		INSERT INTO users (id, login, email, tg, created_at, updated_at, deleted_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)
		ON DUPLICATE KEY UPDATE
			login = VALUES(login),
			email = VALUES(email),
			tg = VALUES(tg),
			updated_at = VALUES(updated_at),
			deleted_at = VALUES(deleted_at)
	`

	_, err := r.db.ExecContext(ctx, query,
		user.ID,
		user.Login,
		user.Email,
		user.Tg,
		user.CreatedAt,
		user.UpdatedAt,
		user.DeletedAt,
	)

	return errors.Wrap(err, "failed to store user")
}

func (r *userRepository) Find(ctx context.Context, id uuid.UUID) (*model.User, error) {
	query := `
		SELECT id, login, email, tg, created_at, updated_at, deleted_at
		FROM users
		WHERE id = ? AND deleted_at IS NULL
	`

	var user struct {
		ID        string         `db:"id"`
		Login     string         `db:"login"`
		Email     string         `db:"email"`
		Tg        sql.NullString `db:"tg"`
		CreatedAt time.Time      `db:"created_at"`
		UpdatedAt time.Time      `db:"updated_at"`
		DeletedAt sql.NullTime   `db:"deleted_at"`
	}

	err := r.db.GetContext(ctx, &user, query, id.String())
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, model.ErrUserNotFound
		}
		return nil, errors.Wrap(err, "failed to find user by id")
	}

	userID, err := uuid.Parse(user.ID)
	if err != nil {
		return nil, errors.Wrap(err, "failed to parse user id")
	}

	return &model.User{
		ID:        userID,
		Login:     user.Login,
		Email:     user.Email,
		Tg:        nullStringToPtr(user.Tg),
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
		DeletedAt: nullTimeToPtr(user.DeletedAt),
	}, nil
}

func (r *userRepository) FindByLogin(ctx context.Context, login string) (*model.User, error) {
	query := `
		SELECT id, login, email, tg, created_at, updated_at, deleted_at
		FROM users
		WHERE login = ? AND deleted_at IS NULL
	`

	var user struct {
		ID        string         `db:"id"`
		Login     string         `db:"login"`
		Email     string         `db:"email"`
		Tg        sql.NullString `db:"tg"`
		CreatedAt time.Time      `db:"created_at"`
		UpdatedAt time.Time      `db:"updated_at"`
		DeletedAt sql.NullTime   `db:"deleted_at"`
	}

	err := r.db.GetContext(ctx, &user, query, login)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, model.ErrUserNotFound
		}
		return nil, errors.Wrap(err, "failed to find user by login")
	}

	userID, err := uuid.Parse(user.ID)
	if err != nil {
		return nil, errors.Wrap(err, "failed to parse user id")
	}

	return &model.User{
		ID:        userID,
		Login:     user.Login,
		Email:     user.Email,
		Tg:        nullStringToPtr(user.Tg),
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
		DeletedAt: nullTimeToPtr(user.DeletedAt),
	}, nil
}

func (r *userRepository) FindByEmail(ctx context.Context, email string) (*model.User, error) {
	query := `
		SELECT id, login, email, tg, created_at, updated_at, deleted_at
		FROM users
		WHERE email = ? AND deleted_at IS NULL
	`

	var user struct {
		ID        string         `db:"id"`
		Login     string         `db:"login"`
		Email     string         `db:"email"`
		Tg        sql.NullString `db:"tg"`
		CreatedAt time.Time      `db:"created_at"`
		UpdatedAt time.Time      `db:"updated_at"`
		DeletedAt sql.NullTime   `db:"deleted_at"`
	}

	err := r.db.GetContext(ctx, &user, query, email)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, model.ErrUserNotFound
		}
		return nil, errors.Wrap(err, "failed to find user by email")
	}

	userID, err := uuid.Parse(user.ID)
	if err != nil {
		return nil, errors.Wrap(err, "failed to parse user id")
	}

	return &model.User{
		ID:        userID,
		Login:     user.Login,
		Email:     user.Email,
		Tg:        nullStringToPtr(user.Tg),
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
		DeletedAt: nullTimeToPtr(user.DeletedAt),
	}, nil
}

func (r *userRepository) Delete(ctx context.Context, id uuid.UUID) error {
	query := `
		UPDATE users
		SET deleted_at = ?
		WHERE id = ? AND deleted_at IS NULL
	`

	result, err := r.db.ExecContext(ctx, query, time.Now(), id.String())
	if err != nil {
		return errors.Wrap(err, "failed to delete user")
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return errors.Wrap(err, "failed to get rows affected")
	}

	if rowsAffected == 0 {
		return model.ErrUserNotFound
	}

	return nil
}

func nullStringToPtr(ns sql.NullString) *string {
	if ns.Valid {
		return &ns.String
	}
	return nil
}

func nullTimeToPtr(nt sql.NullTime) *time.Time {
	if nt.Valid {
		return &nt.Time
	}
	return nil
}