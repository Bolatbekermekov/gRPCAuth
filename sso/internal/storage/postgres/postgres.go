// internal/storage/postgres/storage.go
package postgres

import (
	"authgrpc/sso/internal/domain/models"
	"authgrpc/sso/internal/storage"
	"authgrpc/sso/internal/storage/db"
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Storage struct {
	pool *pgxpool.Pool
	q    db.Querier
}

func New(ctx context.Context, dsn string) (*Storage, error) {
	const op = "storage.postgres.New"

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return &Storage{
		pool: pool,
		q:    db.New(pool),
	}, nil
}

func (s *Storage) Stop() {
	s.pool.Close()
}

// SaveUser аналог твоего SaveUser, но через sqlc
func (s *Storage) SaveUser(ctx context.Context, email string, passHash []byte) (int64, error) {
	const op = "storage.postgres.SaveUser"

	id, err := s.q.CreateUser(ctx, db.CreateUserParams{
		Email:        email,
		PasswordHash: string(passHash),
	})
	if err != nil {
		// ловим уникальный индекс (email UNIQUE)
		var pgErr *pgconn.PgError
		if ok := (err != nil && (                         // pgx может заворачивать ошибки
		(pgx.ErrNoRows != nil && err == pgx.ErrNoRows) || // не наш случай
			false)); ok {
		}
		if errorsAsPg(err, &pgErr) && pgErr.Code == "23505" {
			// unique_violation
			return 0, fmt.Errorf("%s: %w", op, storage.ErrUserExists)
		}
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return id, nil
}

// User по email
func (s *Storage) User(ctx context.Context, email string) (models.User, error) {
	const op = "storage.postgres.User"

	u, err := s.q.GetUserByEmail(ctx, email)
	if err != nil {
		if err == pgx.ErrNoRows {
			return models.User{}, fmt.Errorf("%s: %w", op, storage.ErrUserNotFound)
		}
		return models.User{}, fmt.Errorf("%s: %w", op, err)
	}

	return models.User{
		ID:       u.ID,
		Email:    u.Email,
		PassHash: []byte(u.PasswordHash),
		IsAdmin:  u.IsAdmin,
	}, nil
}

// App по id
func (s *Storage) App(ctx context.Context, id int64) (models.App, error) {
	const op = "storage.postgres.App"

	a, err := s.q.GetAppByID(ctx, id)
	if err != nil {
		if err == pgx.ErrNoRows {
			return models.App{}, fmt.Errorf("%s: %w", op, storage.ErrAppNotFound)
		}
		return models.App{}, fmt.Errorf("%s: %w", op, err)
	}

	return models.App{
		ID:     a.ID,
		Name:   a.Name,
		Secret: a.Secret,
	}, nil
}

func (s *Storage) IsAdmin(ctx context.Context, userID int64) (bool, error) {
	const op = "storage.postgres.IsAdmin"

	isAdmin, err := s.q.IsAdmin(ctx, userID)
	if err != nil {
		if err == pgx.ErrNoRows {
			return false, fmt.Errorf("%s: %w", op, storage.ErrUserNotFound)
		}
		return false, fmt.Errorf("%s: %w", op, err)
	}
	return isAdmin, nil
}

// helper
func errorsAsPg(err error, target **pgconn.PgError) bool {
	// стандартный errors.As с типом *pgconn.PgError
	return errors.As(err, target)
}
