package usecases

import (
	"context"

	"github.com/google/uuid"
	"github.com/yourusername/todo-app/internal/domain"
	"github.com/yourusername/todo-app/internal/ports"
)

type CreateCategoryUseCase struct {
	categoryRepo ports.CategoryRepository
}

func NewCreateCategoryUseCase(categoryRepo ports.CategoryRepository) *CreateCategoryUseCase {
	return &CreateCategoryUseCase{categoryRepo: categoryRepo}
}

func (uc *CreateCategoryUseCase) Execute(ctx context.Context, userID uuid.UUID, name, color string) (*domain.Category, error) {
	category := &domain.Category{
		UserID: userID,
		Name:   name,
	}

	if color != "" {
		category.Color = &color
	}

	if err := uc.categoryRepo.Create(ctx, category); err != nil {
		return nil, err
	}

	return category, nil
}

type ListCategoriesUseCase struct {
	categoryRepo ports.CategoryRepository
}

func NewListCategoriesUseCase(categoryRepo ports.CategoryRepository) *ListCategoriesUseCase {
	return &ListCategoriesUseCase{categoryRepo: categoryRepo}
}

func (uc *ListCategoriesUseCase) Execute(ctx context.Context, userID uuid.UUID) ([]*domain.Category, error) {
	return uc.categoryRepo.FindByUserID(ctx, userID)
}

type UpdateCategoryUseCase struct {
	categoryRepo ports.CategoryRepository
}

func NewUpdateCategoryUseCase(categoryRepo ports.CategoryRepository) *UpdateCategoryUseCase {
	return &UpdateCategoryUseCase{categoryRepo: categoryRepo}
}

func (uc *UpdateCategoryUseCase) Execute(ctx context.Context, categoryID, userID uuid.UUID, name, color string) (*domain.Category, error) {
	category, err := uc.categoryRepo.FindByID(ctx, categoryID)
	if err != nil {
		return nil, err
	}

	if category.UserID != userID {
		return nil, domain.ErrUnauthorized
	}

	category.Name = name
	if color != "" {
		category.Color = &color
	} else {
		category.Color = nil
	}

	if err := uc.categoryRepo.Update(ctx, category); err != nil {
		return nil, err
	}

	return category, nil
}

type DeleteCategoryUseCase struct {
	categoryRepo ports.CategoryRepository
}

func NewDeleteCategoryUseCase(categoryRepo ports.CategoryRepository) *DeleteCategoryUseCase {
	return &DeleteCategoryUseCase{categoryRepo: categoryRepo}
}

func (uc *DeleteCategoryUseCase) Execute(ctx context.Context, categoryID, userID uuid.UUID) error {
	category, err := uc.categoryRepo.FindByID(ctx, categoryID)
	if err != nil {
		return err
	}

	if category.UserID != userID {
		return domain.ErrUnauthorized
	}

	return uc.categoryRepo.Delete(ctx, categoryID)
}
