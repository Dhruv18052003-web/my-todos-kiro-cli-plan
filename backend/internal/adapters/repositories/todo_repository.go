package repositories

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/yourusername/todo-app/db/sqlc"
	"github.com/yourusername/todo-app/internal/domain"
	"github.com/yourusername/todo-app/internal/ports"
)

type PostgresTodoRepository struct {
	db      *pgxpool.Pool
	queries *sqlc.Queries
}

func NewPostgresTodoRepository(db *pgxpool.Pool) *PostgresTodoRepository {
	return &PostgresTodoRepository{
		db:      db,
		queries: sqlc.New(db),
	}
}

func (r *PostgresTodoRepository) Create(ctx context.Context, todo *domain.Todo) error {
	var categoryID pgtype.UUID
	if todo.CategoryID != nil {
		categoryID = pgtype.UUID{Bytes: *todo.CategoryID, Valid: true}
	}

	var description pgtype.Text
	if todo.Description != nil {
		description = pgtype.Text{String: *todo.Description, Valid: true}
	}

	var dueDate pgtype.Timestamp
	if todo.DueDate != nil {
		dueDate = pgtype.Timestamp{Time: *todo.DueDate, Valid: true}
	}

	result, err := r.queries.CreateTodo(ctx, sqlc.CreateTodoParams{
		UserID:      pgtype.UUID{Bytes: todo.UserID, Valid: true},
		CategoryID:  categoryID,
		Title:       todo.Title,
		Description: description,
		Status:      sqlc.TodoStatus(todo.Status),
		Priority:    sqlc.TodoPriority(todo.Priority),
		DueDate:     dueDate,
	})
	if err != nil {
		return err
	}

	todo.ID = uuid.UUID(result.ID.Bytes)
	todo.CreatedAt = result.CreatedAt.Time
	todo.UpdatedAt = result.UpdatedAt.Time
	return nil
}

func (r *PostgresTodoRepository) FindByID(ctx context.Context, id uuid.UUID) (*domain.Todo, error) {
	pgID := pgtype.UUID{Bytes: id, Valid: true}
	result, err := r.queries.GetTodoByID(ctx, pgID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrTodoNotFound
		}
		return nil, err
	}

	return r.mapToDomain(result), nil
}

func (r *PostgresTodoRepository) FindByUserID(ctx context.Context, userID uuid.UUID, filters ports.TodoFilters) ([]*domain.Todo, error) {
	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}
	results, err := r.queries.ListTodosByUserID(ctx, pgUserID)
	if err != nil {
		return nil, err
	}

	todos := make([]*domain.Todo, 0, len(results))
	for _, result := range results {
		todo := r.mapToDomain(result)

		// Apply filters
		if filters.Status != nil && todo.Status != *filters.Status {
			continue
		}
		if filters.Priority != nil && todo.Priority != *filters.Priority {
			continue
		}
		if filters.CategoryID != nil {
			if todo.CategoryID == nil || *todo.CategoryID != *filters.CategoryID {
				continue
			}
		}
		if filters.Search != "" {
			// Simple case-insensitive search in title and description
			searchLower := strings.ToLower(filters.Search)
			titleMatch := strings.Contains(strings.ToLower(todo.Title), searchLower)
			descMatch := false
			if todo.Description != nil {
				descMatch = strings.Contains(strings.ToLower(*todo.Description), searchLower)
			}
			if !titleMatch && !descMatch {
				continue
			}
		}

		todos = append(todos, todo)
	}

	return todos, nil
}

func (r *PostgresTodoRepository) Update(ctx context.Context, todo *domain.Todo) error {
	var categoryID pgtype.UUID
	if todo.CategoryID != nil {
		categoryID = pgtype.UUID{Bytes: *todo.CategoryID, Valid: true}
	}

	var description pgtype.Text
	if todo.Description != nil {
		description = pgtype.Text{String: *todo.Description, Valid: true}
	}

	var dueDate pgtype.Timestamp
	if todo.DueDate != nil {
		dueDate = pgtype.Timestamp{Time: *todo.DueDate, Valid: true}
	}

	var completedAt pgtype.Timestamp
	if todo.CompletedAt != nil {
		completedAt = pgtype.Timestamp{Time: *todo.CompletedAt, Valid: true}
	}

	result, err := r.queries.UpdateTodo(ctx, sqlc.UpdateTodoParams{
		ID:          pgtype.UUID{Bytes: todo.ID, Valid: true},
		CategoryID:  categoryID,
		Title:       todo.Title,
		Description: description,
		Status:      sqlc.TodoStatus(todo.Status),
		Priority:    sqlc.TodoPriority(todo.Priority),
		DueDate:     dueDate,
		CompletedAt: completedAt,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.ErrTodoNotFound
		}
		return err
	}

	todo.UpdatedAt = result.UpdatedAt.Time
	return nil
}

func (r *PostgresTodoRepository) Delete(ctx context.Context, id uuid.UUID) error {
	pgID := pgtype.UUID{Bytes: id, Valid: true}
	return r.queries.DeleteTodo(ctx, pgID)
}

func (r *PostgresTodoRepository) mapToDomain(result sqlc.Todo) *domain.Todo {
	todo := &domain.Todo{
		ID:        uuid.UUID(result.ID.Bytes),
		UserID:    uuid.UUID(result.UserID.Bytes),
		Title:     result.Title,
		Status:    domain.TodoStatus(result.Status),
		Priority:  domain.TodoPriority(result.Priority),
		CreatedAt: result.CreatedAt.Time,
		UpdatedAt: result.UpdatedAt.Time,
	}

	if result.CategoryID.Valid {
		catID := uuid.UUID(result.CategoryID.Bytes)
		todo.CategoryID = &catID
	}

	if result.Description.Valid {
		todo.Description = &result.Description.String
	}

	if result.DueDate.Valid {
		todo.DueDate = &result.DueDate.Time
	}

	if result.CompletedAt.Valid {
		todo.CompletedAt = &result.CompletedAt.Time
	}

	return todo
}
