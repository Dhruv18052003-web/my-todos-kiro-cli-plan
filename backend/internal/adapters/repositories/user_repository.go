package repositories

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/yourusername/todo-app/db/sqlc"
	"github.com/yourusername/todo-app/internal/domain"
)

type PostgresUserRepository struct {
	db      *pgxpool.Pool
	queries *sqlc.Queries
}

func NewPostgresUserRepository(db *pgxpool.Pool) *PostgresUserRepository {
	return &PostgresUserRepository{
		db:      db,
		queries: sqlc.New(db),
	}
}

func (r *PostgresUserRepository) Create(ctx context.Context, user *domain.User) error {
	result, err := r.queries.CreateUser(ctx, sqlc.CreateUserParams{
		Email:        user.Email,
		PasswordHash: user.PasswordHash,
		Name:         user.Name,
	})
	if err != nil {
		// Check for unique constraint violation
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			// 23505 is unique_violation error code
			if pgErr.Code == "23505" {
				return domain.ErrEmailAlreadyExists
			}
		}
		// Log for debugging
		println("Create user error:", err.Error())
		return err
	}

	user.ID = uuid.UUID(result.ID.Bytes)
	user.CreatedAt = result.CreatedAt.Time
	user.UpdatedAt = result.UpdatedAt.Time
	return nil
}

func (r *PostgresUserRepository) FindByEmail(ctx context.Context, email string) (*domain.User, error) {
	result, err := r.queries.GetUserByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrUserNotFound
		}
		return nil, err
	}

	return &domain.User{
		ID:           uuid.UUID(result.ID.Bytes),
		Email:        result.Email,
		PasswordHash: result.PasswordHash,
		Name:         result.Name,
		CreatedAt:    result.CreatedAt.Time,
		UpdatedAt:    result.UpdatedAt.Time,
	}, nil
}

func (r *PostgresUserRepository) FindByID(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	pgID := pgtype.UUID{Bytes: id, Valid: true}
	result, err := r.queries.GetUserByID(ctx, pgID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrUserNotFound
		}
		return nil, err
	}

	return &domain.User{
		ID:           uuid.UUID(result.ID.Bytes),
		Email:        result.Email,
		PasswordHash: result.PasswordHash,
		Name:         result.Name,
		CreatedAt:    result.CreatedAt.Time,
		UpdatedAt:    result.UpdatedAt.Time,
	}, nil
}

type PostgresRefreshTokenRepository struct {
	db      *pgxpool.Pool
	queries *sqlc.Queries
}

func NewPostgresRefreshTokenRepository(db *pgxpool.Pool) *PostgresRefreshTokenRepository {
	return &PostgresRefreshTokenRepository{
		db:      db,
		queries: sqlc.New(db),
	}
}

func (r *PostgresRefreshTokenRepository) Create(ctx context.Context, token *domain.RefreshToken) error {
	pgUserID := pgtype.UUID{Bytes: token.UserID, Valid: true}
	result, err := r.queries.CreateRefreshToken(ctx, sqlc.CreateRefreshTokenParams{
		UserID:    pgUserID,
		Token:     token.Token,
		ExpiresAt: pgtype.Timestamp{Time: token.ExpiresAt, Valid: true},
	})
	if err != nil {
		return err
	}

	token.ID = uuid.UUID(result.ID.Bytes)
	token.CreatedAt = result.CreatedAt.Time
	return nil
}

func (r *PostgresRefreshTokenRepository) FindByToken(ctx context.Context, token string) (*domain.RefreshToken, error) {
	result, err := r.queries.GetRefreshToken(ctx, token)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrInvalidToken
		}
		return nil, err
	}

	if result.ExpiresAt.Time.Before(time.Now()) {
		return nil, domain.ErrTokenExpired
	}

	return &domain.RefreshToken{
		ID:        uuid.UUID(result.ID.Bytes),
		UserID:    uuid.UUID(result.UserID.Bytes),
		Token:     result.Token,
		ExpiresAt: result.ExpiresAt.Time,
		CreatedAt: result.CreatedAt.Time,
	}, nil
}

func (r *PostgresRefreshTokenRepository) DeleteByToken(ctx context.Context, token string) error {
	return r.queries.DeleteRefreshToken(ctx, token)
}

func (r *PostgresRefreshTokenRepository) DeleteByUserID(ctx context.Context, userID uuid.UUID) error {
	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}
	return r.queries.DeleteUserRefreshTokens(ctx, pgUserID)
}

func (r *PostgresRefreshTokenRepository) DeleteExpired(ctx context.Context) error {
	return r.queries.DeleteExpiredTokens(ctx)
}
