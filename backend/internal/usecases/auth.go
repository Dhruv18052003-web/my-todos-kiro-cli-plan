package usecases

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/yourusername/todo-app/internal/domain"
	"github.com/yourusername/todo-app/internal/ports"
)

type RegisterUserUseCase struct {
	userRepo        ports.UserRepository
	passwordService ports.PasswordService
}

func NewRegisterUserUseCase(userRepo ports.UserRepository, passwordService ports.PasswordService) *RegisterUserUseCase {
	return &RegisterUserUseCase{
		userRepo:        userRepo,
		passwordService: passwordService,
	}
}

func (uc *RegisterUserUseCase) Execute(ctx context.Context, email, password, name string) (*domain.User, error) {
	if err := domain.ValidateEmail(email); err != nil {
		return nil, err
	}

	if err := domain.ValidatePassword(password); err != nil {
		return nil, err
	}

	// Check if email already exists
	existingUser, err := uc.userRepo.FindByEmail(ctx, email)
	if err == nil && existingUser != nil {
		return nil, domain.ErrEmailAlreadyExists
	}
	if err != nil && err != domain.ErrUserNotFound {
		return nil, err
	}

	hashedPassword, err := uc.passwordService.HashPassword(password)
	if err != nil {
		return nil, err
	}

	user := &domain.User{
		Email:        email,
		PasswordHash: hashedPassword,
		Name:         name,
	}

	if err := uc.userRepo.Create(ctx, user); err != nil {
		return nil, err
	}

	return user, nil
}

type LoginUserUseCase struct {
	userRepo           ports.UserRepository
	refreshTokenRepo   ports.RefreshTokenRepository
	passwordService    ports.PasswordService
	tokenService       ports.TokenService
	refreshTokenExpiry time.Duration
}

func NewLoginUserUseCase(
	userRepo ports.UserRepository,
	refreshTokenRepo ports.RefreshTokenRepository,
	passwordService ports.PasswordService,
	tokenService ports.TokenService,
) *LoginUserUseCase {
	return &LoginUserUseCase{
		userRepo:           userRepo,
		refreshTokenRepo:   refreshTokenRepo,
		passwordService:    passwordService,
		tokenService:       tokenService,
		refreshTokenExpiry: 7 * 24 * time.Hour,
	}
}

func (uc *LoginUserUseCase) Execute(ctx context.Context, email, password string) (string, string, error) {
	user, err := uc.userRepo.FindByEmail(ctx, email)
	if err != nil {
		return "", "", domain.ErrInvalidCredentials
	}

	if err := uc.passwordService.ComparePassword(user.PasswordHash, password); err != nil {
		return "", "", domain.ErrInvalidCredentials
	}

	accessToken, err := uc.tokenService.GenerateAccessToken(user.ID, user.Email)
	if err != nil {
		return "", "", err
	}

	refreshToken, err := uc.tokenService.GenerateRefreshToken()
	if err != nil {
		return "", "", err
	}

	refreshTokenEntity := &domain.RefreshToken{
		UserID:    user.ID,
		Token:     refreshToken,
		ExpiresAt: time.Now().Add(uc.refreshTokenExpiry),
	}

	if err := uc.refreshTokenRepo.Create(ctx, refreshTokenEntity); err != nil {
		return "", "", err
	}

	return accessToken, refreshToken, nil
}

type RefreshTokenUseCase struct {
	userRepo         ports.UserRepository
	refreshTokenRepo ports.RefreshTokenRepository
	tokenService     ports.TokenService
}

func NewRefreshTokenUseCase(
	userRepo ports.UserRepository,
	refreshTokenRepo ports.RefreshTokenRepository,
	tokenService ports.TokenService,
) *RefreshTokenUseCase {
	return &RefreshTokenUseCase{
		userRepo:         userRepo,
		refreshTokenRepo: refreshTokenRepo,
		tokenService:     tokenService,
	}
}

func (uc *RefreshTokenUseCase) Execute(ctx context.Context, refreshToken string) (string, error) {
	tokenEntity, err := uc.refreshTokenRepo.FindByToken(ctx, refreshToken)
	if err != nil {
		return "", err
	}

	user, err := uc.userRepo.FindByID(ctx, tokenEntity.UserID)
	if err != nil {
		return "", domain.ErrUserNotFound
	}

	accessToken, err := uc.tokenService.GenerateAccessToken(user.ID, user.Email)
	if err != nil {
		return "", err
	}

	return accessToken, nil
}

type LogoutUseCase struct {
	refreshTokenRepo ports.RefreshTokenRepository
}

func NewLogoutUseCase(refreshTokenRepo ports.RefreshTokenRepository) *LogoutUseCase {
	return &LogoutUseCase{
		refreshTokenRepo: refreshTokenRepo,
	}
}

func (uc *LogoutUseCase) Execute(ctx context.Context, refreshToken string) error {
	return uc.refreshTokenRepo.DeleteByToken(ctx, refreshToken)
}

func (uc *LogoutUseCase) LogoutAll(ctx context.Context, userID uuid.UUID) error {
	return uc.refreshTokenRepo.DeleteByUserID(ctx, userID)
}
