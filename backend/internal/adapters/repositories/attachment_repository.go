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

type PostgresAttachmentRepository struct {
	db      *pgxpool.Pool
	queries *sqlc.Queries
}

func NewPostgresAttachmentRepository(db *pgxpool.Pool) *PostgresAttachmentRepository {
	return &PostgresAttachmentRepository{
		db:      db,
		queries: sqlc.New(db),
	}
}

func (r *PostgresAttachmentRepository) Create(ctx context.Context, attachment *domain.Attachment) error {
	result, err := r.queries.CreateAttachment(ctx, sqlc.CreateAttachmentParams{
		TodoID:           pgtype.UUID{Bytes: attachment.TodoID, Valid: true},
		Filename:         attachment.Filename,
		OriginalFilename: attachment.OriginalFilename,
		FileSize:         attachment.FileSize,
		MimeType:         attachment.MimeType,
		StoragePath:      attachment.StoragePath,
	})
	if err != nil {
		return err
	}

	attachment.ID = uuid.UUID(result.ID.Bytes)
	attachment.CreatedAt = result.CreatedAt.Time
	return nil
}

func (r *PostgresAttachmentRepository) FindByID(ctx context.Context, id uuid.UUID) (*domain.Attachment, error) {
	pgID := pgtype.UUID{Bytes: id, Valid: true}
	result, err := r.queries.GetAttachmentByID(ctx, pgID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrAttachmentNotFound
		}
		return nil, err
	}

	return &domain.Attachment{
		ID:               uuid.UUID(result.ID.Bytes),
		TodoID:           uuid.UUID(result.TodoID.Bytes),
		Filename:         result.Filename,
		OriginalFilename: result.OriginalFilename,
		FileSize:         result.FileSize,
		MimeType:         result.MimeType,
		StoragePath:      result.StoragePath,
		CreatedAt:        result.CreatedAt.Time,
	}, nil
}

func (r *PostgresAttachmentRepository) FindByTodoID(ctx context.Context, todoID uuid.UUID) ([]*domain.Attachment, error) {
	pgTodoID := pgtype.UUID{Bytes: todoID, Valid: true}
	results, err := r.queries.ListAttachmentsByTodoID(ctx, pgTodoID)
	if err != nil {
		return nil, err
	}

	attachments := make([]*domain.Attachment, len(results))
	for i, result := range results {
		attachments[i] = &domain.Attachment{
			ID:               uuid.UUID(result.ID.Bytes),
			TodoID:           uuid.UUID(result.TodoID.Bytes),
			Filename:         result.Filename,
			OriginalFilename: result.OriginalFilename,
			FileSize:         result.FileSize,
			MimeType:         result.MimeType,
			StoragePath:      result.StoragePath,
			CreatedAt:        result.CreatedAt.Time,
		}
	}

	return attachments, nil
}

func (r *PostgresAttachmentRepository) Delete(ctx context.Context, id uuid.UUID) error {
	pgID := pgtype.UUID{Bytes: id, Valid: true}
	return r.queries.DeleteAttachment(ctx, pgID)
}
