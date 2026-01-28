package usecases

import (
	"context"
	"fmt"
	"path/filepath"

	"github.com/google/uuid"
	"github.com/yourusername/todo-app/internal/domain"
	"github.com/yourusername/todo-app/internal/ports"
)

type UploadAttachmentUseCase struct {
	attachmentRepo ports.AttachmentRepository
	todoRepo       ports.TodoRepository
	storageService ports.StorageService
}

func NewUploadAttachmentUseCase(
	attachmentRepo ports.AttachmentRepository,
	todoRepo ports.TodoRepository,
	storageService ports.StorageService,
) *UploadAttachmentUseCase {
	return &UploadAttachmentUseCase{
		attachmentRepo: attachmentRepo,
		todoRepo:       todoRepo,
		storageService: storageService,
	}
}

func (uc *UploadAttachmentUseCase) Execute(ctx context.Context, todoID, userID uuid.UUID, originalFilename, mimeType string, data []byte) (*domain.Attachment, error) {
	todo, err := uc.todoRepo.FindByID(ctx, todoID)
	if err != nil {
		return nil, err
	}

	if todo.UserID != userID {
		return nil, domain.ErrUnauthorized
	}

	ext := filepath.Ext(originalFilename)
	filename := fmt.Sprintf("%s%s", uuid.New().String(), ext)

	storagePath, err := uc.storageService.Save(ctx, filename, data)
	if err != nil {
		return nil, err
	}

	attachment := &domain.Attachment{
		TodoID:           todoID,
		Filename:         filename,
		OriginalFilename: originalFilename,
		FileSize:         int64(len(data)),
		MimeType:         mimeType,
		StoragePath:      storagePath,
	}

	if err := uc.attachmentRepo.Create(ctx, attachment); err != nil {
		_ = uc.storageService.Delete(ctx, storagePath)
		return nil, err
	}

	return attachment, nil
}

type ListAttachmentsUseCase struct {
	attachmentRepo ports.AttachmentRepository
	todoRepo       ports.TodoRepository
}

func NewListAttachmentsUseCase(
	attachmentRepo ports.AttachmentRepository,
	todoRepo ports.TodoRepository,
) *ListAttachmentsUseCase {
	return &ListAttachmentsUseCase{
		attachmentRepo: attachmentRepo,
		todoRepo:       todoRepo,
	}
}

func (uc *ListAttachmentsUseCase) Execute(ctx context.Context, todoID, userID uuid.UUID) ([]*domain.Attachment, error) {
	todo, err := uc.todoRepo.FindByID(ctx, todoID)
	if err != nil {
		return nil, err
	}

	if todo.UserID != userID {
		return nil, domain.ErrUnauthorized
	}

	return uc.attachmentRepo.FindByTodoID(ctx, todoID)
}

type DownloadAttachmentUseCase struct {
	attachmentRepo ports.AttachmentRepository
	todoRepo       ports.TodoRepository
	storageService ports.StorageService
}

func NewDownloadAttachmentUseCase(
	attachmentRepo ports.AttachmentRepository,
	todoRepo ports.TodoRepository,
	storageService ports.StorageService,
) *DownloadAttachmentUseCase {
	return &DownloadAttachmentUseCase{
		attachmentRepo: attachmentRepo,
		todoRepo:       todoRepo,
		storageService: storageService,
	}
}

func (uc *DownloadAttachmentUseCase) Execute(ctx context.Context, attachmentID, userID uuid.UUID) (*domain.Attachment, []byte, error) {
	attachment, err := uc.attachmentRepo.FindByID(ctx, attachmentID)
	if err != nil {
		return nil, nil, err
	}

	todo, err := uc.todoRepo.FindByID(ctx, attachment.TodoID)
	if err != nil {
		return nil, nil, err
	}

	if todo.UserID != userID {
		return nil, nil, domain.ErrUnauthorized
	}

	data, err := uc.storageService.Get(ctx, attachment.StoragePath)
	if err != nil {
		return nil, nil, err
	}

	return attachment, data, nil
}

type DeleteAttachmentUseCase struct {
	attachmentRepo ports.AttachmentRepository
	todoRepo       ports.TodoRepository
	storageService ports.StorageService
}

func NewDeleteAttachmentUseCase(
	attachmentRepo ports.AttachmentRepository,
	todoRepo ports.TodoRepository,
	storageService ports.StorageService,
) *DeleteAttachmentUseCase {
	return &DeleteAttachmentUseCase{
		attachmentRepo: attachmentRepo,
		todoRepo:       todoRepo,
		storageService: storageService,
	}
}

func (uc *DeleteAttachmentUseCase) Execute(ctx context.Context, attachmentID, userID uuid.UUID) error {
	attachment, err := uc.attachmentRepo.FindByID(ctx, attachmentID)
	if err != nil {
		return err
	}

	todo, err := uc.todoRepo.FindByID(ctx, attachment.TodoID)
	if err != nil {
		return err
	}

	if todo.UserID != userID {
		return domain.ErrUnauthorized
	}

	if err := uc.attachmentRepo.Delete(ctx, attachmentID); err != nil {
		return err
	}

	_ = uc.storageService.Delete(ctx, attachment.StoragePath)
	return nil
}
