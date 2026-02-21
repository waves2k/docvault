package service

import (
	"context"
	"time"

	"github.com/google/uuid"
	dto "github.com/waves2k/docvault/internal/DTO"
	"github.com/waves2k/docvault/internal/domain"
	"github.com/waves2k/docvault/internal/pkg/hash"
	"github.com/waves2k/docvault/internal/pkg/jwt"
	"github.com/waves2k/docvault/internal/repository"
)

type RegisterRequest struct {
	Email    string `json:"email" validate:"required"`
	Password string `json:"password" validate:"required"`
}

type LoginRequest struct {
	Email    string `json:"email" validate:"required"`
	Password string `json:"password" validate:"required"`
}

type AuthResponse struct {
	Token string       `json:"token"`
	User  *domain.User `json:"user"`
}

type AuthService struct {
	userRepo  *repository.UserRepo
	JWTSecret string
}

func NewAuthService(userRepo *repository.UserRepo, jwtSecret string) *AuthService {
	return &AuthService{
		userRepo:  userRepo,
		JWTSecret: jwtSecret,
	}
}

func (s *AuthService) Register(ctx context.Context, request RegisterRequest) (*dto.UserDTO, error) {
	existingUser, err := s.userRepo.GetByEmail(ctx, request.Email)
	if err != nil {
		return nil, err
	}
	if existingUser != nil {
		return nil, ErrUserAlreadyExists
	}
	hashedPassword, err := hash.HashPassword(request.Password)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	user := domain.User{
		Id:           uuid.New(),
		Email:        request.Email,
		PasswordHash: hashedPassword,
		Role:         string(domain.RoleUser),
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	// cache to Redis
	// сделать в 2 горутины создание в бд и в кэш redis.
	if err := s.userRepo.Create(ctx, &user); err != nil {
		return nil, err
	}
	token, err := jwt.GenerateToken(
		user.Id,
		user.Email,
		user.Role,
		s.JWTSecret,
	)
	if err != nil {
		return nil, err
	}
	return &dto.UserDTO{
		Id:    user.Id,
		Token: token,
	}, nil
}

func (s *AuthService) Login(ctx context.Context, request LoginRequest) (*dto.UserDTO, error) {
	user, err := s.userRepo.GetByEmail(ctx, request.Email)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, ErrInvalidCredentials
	}
	if !hash.CheckPassword(request.Password, user.PasswordHash) {
		return nil, ErrInvalidCredentials
	}
	token, err := jwt.GenerateToken(user.Id, user.Email, user.Role, s.JWTSecret)
	if err != nil {
		return nil, err
	}
	return &dto.UserDTO{
		Id:    user.Id,
		Token: token,
	}, nil
}
