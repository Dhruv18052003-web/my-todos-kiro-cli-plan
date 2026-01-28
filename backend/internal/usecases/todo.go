package usecases

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/yourusername/todo-app/internal/domain"
	"github.com/yourusername/todo-app/internal/ports"
)

type CreateTodoUseCase struct {
	todoRepo ports.TodoRepository
}

func NewCreateTodoUseCase(todoRepo ports.TodoRepository) *CreateTodoUseCase {
	return &CreateTodoUseCase{todoRepo: todoRepo}
}

func (uc *CreateTodoUseCase) Execute(ctx context.Context, userID uuid.UUID, title, description string, status domain.TodoStatus, priority domain.TodoPriority, categoryID *uuid.UUID, dueDate *time.Time) (*domain.Todo, error) {
	todo := &domain.Todo{
		UserID:     userID,
		CategoryID: categoryID,
		Title:      title,
		Status:     status,
		Priority:   priority,
		DueDate:    dueDate,
	}

	if description != "" {
		todo.Description = &description
	}

	if err := uc.todoRepo.Create(ctx, todo); err != nil {
		return nil, err
	}

	return todo, nil
}

type GetTodoUseCase struct {
	todoRepo ports.TodoRepository
}

func NewGetTodoUseCase(todoRepo ports.TodoRepository) *GetTodoUseCase {
	return &GetTodoUseCase{todoRepo: todoRepo}
}

func (uc *GetTodoUseCase) Execute(ctx context.Context, todoID, userID uuid.UUID) (*domain.Todo, error) {
	todo, err := uc.todoRepo.FindByID(ctx, todoID)
	if err != nil {
		return nil, err
	}

	if todo.UserID != userID {
		return nil, domain.ErrUnauthorized
	}

	return todo, nil
}

type ListTodosUseCase struct {
	todoRepo ports.TodoRepository
}

func NewListTodosUseCase(todoRepo ports.TodoRepository) *ListTodosUseCase {
	return &ListTodosUseCase{todoRepo: todoRepo}
}

func (uc *ListTodosUseCase) Execute(ctx context.Context, userID uuid.UUID, filters ports.TodoFilters) ([]*domain.Todo, error) {
	return uc.todoRepo.FindByUserID(ctx, userID, filters)
}

type UpdateTodoUseCase struct {
	todoRepo ports.TodoRepository
}

func NewUpdateTodoUseCase(todoRepo ports.TodoRepository) *UpdateTodoUseCase {
	return &UpdateTodoUseCase{todoRepo: todoRepo}
}

func (uc *UpdateTodoUseCase) Execute(ctx context.Context, todoID, userID uuid.UUID, title, description string, status domain.TodoStatus, priority domain.TodoPriority, categoryID *uuid.UUID, dueDate *time.Time) (*domain.Todo, error) {
	todo, err := uc.todoRepo.FindByID(ctx, todoID)
	if err != nil {
		return nil, err
	}

	if todo.UserID != userID {
		return nil, domain.ErrUnauthorized
	}

	todo.Title = title
	todo.Status = status
	todo.Priority = priority
	todo.CategoryID = categoryID
	todo.DueDate = dueDate

	if description != "" {
		todo.Description = &description
	} else {
		todo.Description = nil
	}

	if status == domain.StatusCompleted && todo.CompletedAt == nil {
		now := time.Now()
		todo.CompletedAt = &now
	} else if status != domain.StatusCompleted {
		todo.CompletedAt = nil
	}

	if err := uc.todoRepo.Update(ctx, todo); err != nil {
		return nil, err
	}

	return todo, nil
}

type DeleteTodoUseCase struct {
	todoRepo ports.TodoRepository
}

func NewDeleteTodoUseCase(todoRepo ports.TodoRepository) *DeleteTodoUseCase {
	return &DeleteTodoUseCase{todoRepo: todoRepo}
}

func (uc *DeleteTodoUseCase) Execute(ctx context.Context, todoID, userID uuid.UUID) error {
	todo, err := uc.todoRepo.FindByID(ctx, todoID)
	if err != nil {
		return err
	}

	if todo.UserID != userID {
		return domain.ErrUnauthorized
	}

	return uc.todoRepo.Delete(ctx, todoID)
}
