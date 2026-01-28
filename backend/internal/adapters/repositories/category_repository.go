package repositories

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/yourusername/todo-app/db/sqlc"
	"github.com/yourusername/todo-app/internal/domain"
)

type PostgresCategoryRepository struct {
	db      *pgxpool.Pool
	queries *sqlc.Queries
}

func NewPostgresCategoryRepository(db *pgxpool.Pool) *PostgresCategoryRepository {
	return &PostgresCategoryRepository{
		db:      db,
		queries: sqlc.New(db),
	}
}

func (r *PostgresCategoryRepository) Create(ctx context.Context, category *domain.Category) error {
	var color pgtype.Text
	if category.Color != nil {
		color = pgtype.Text{String: *category.Color, Valid: true}
	}

	result, err := r.queries.CreateCategory(ctx, sqlc.CreateCategoryParams{
		UserID: pgtype.UUID{Bytes: category.UserID, Valid: true},
		Name:   category.Name,
		Color:  color,
	})
	if err != nil {
		return err
	}

	category.ID = uuid.UUID(result.ID.Bytes)
	category.CreatedAt = result.CreatedAt.Time
	category.UpdatedAt = result.UpdatedAt.Time
	return nil
}

func (r *PostgresCategoryRepository) FindByID(ctx context.Context, id uuid.UUID) (*domain.Category, error) {
	pgID := pgtype.UUID{Bytes: id, Valid: true}
	result, err := r.queries.GetCategoryByID(ctx, pgID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrCategoryNotFound
		}
		return nil, err
	}

	return r.mapToDomain(result), nil
}

func (r *PostgresCategoryRepository) FindByUserID(ctx context.Context, userID uuid.UUID) ([]*domain.Category, error) {
	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}
	results, err := r.queries.ListCategoriesByUserID(ctx, pgUserID)
	if err != nil {
		return nil, err
	}

	categories := make([]*domain.Category, len(results))
	for i, result := range results {
		categories[i] = r.mapToDomain(result)
	}

	return categories, nil
}

func (r *PostgresCategoryRepository) Update(ctx context.Context, category *domain.Category) error {
	var color pgtype.Text
	if category.Color != nil {
		color = pgtype.Text{String: *category.Color, Valid: true}
	}

	result, err := r.queries.UpdateCategory(ctx, sqlc.UpdateCategoryParams{
		ID:    pgtype.UUID{Bytes: category.ID, Valid: true},
		Name:  category.Name,
		Color: color,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.ErrCategoryNotFound
		}
		return err
	}

	category.UpdatedAt = result.UpdatedAt.Time
	return nil
}

func (r *PostgresCategoryRepository) Delete(ctx context.Context, id uuid.UUID) error {
	pgID := pgtype.UUID{Bytes: id, Valid: true}
	return r.queries.DeleteCategory(ctx, pgID)
}

func (r *PostgresCategoryRepository) mapToDomain(result sqlc.Category) *domain.Category {
	category := &domain.Category{
		ID:        uuid.UUID(result.ID.Bytes),
		UserID:    uuid.UUID(result.UserID.Bytes),
		Name:      result.Name,
		CreatedAt: result.CreatedAt.Time,
		UpdatedAt: result.UpdatedAt.Time,
	}

	if result.Color.Valid {
		category.Color = &result.Color.String
	}

	return category
}
