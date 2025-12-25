package services

import (
	"context"

	"github.com/google/uuid"
	"github.com/sonsonha/e-commerce-api-go/internal/errors"
	"github.com/sonsonha/e-commerce-api-go/internal/models"
	"github.com/sonsonha/e-commerce-api-go/internal/repositories"
	"github.com/sonsonha/e-commerce-api-go/internal/utils"
)

// UserService is business logic layer for users
// Service layer handles business logic, validation, and orchestration
type UserService struct {
	userRepo   repositories.UserRepository
	jwtService *utils.JWTService
}

func NewUserService(userRepo repositories.UserRepository, jwtService *utils.JWTService) *UserService {
	return &UserService{
		userRepo:   userRepo,
		jwtService: jwtService,
	}
}

// Register creates a new user
// Business logic: hash password, check email unique, generate tokens
func (s *UserService) Register(ctx context.Context, req *models.UserCreateRequest) (*models.UserResponse, *utils.TokenPair, error) {
	// Check if email already exists
	existingUser, err := s.userRepo.GetByEmail(ctx, req.Email)
	if err != nil {
		return nil, nil, &errors.ErrInternal{Message: "failed to check email", Err: err}
	}
	if existingUser != nil {
		return nil, nil, &errors.ErrConflict{Message: "email already exists"}
	}

	// Hash password
	passwordHash, err := utils.HashPassword(req.Password)
	if err != nil {
		return nil, nil, &errors.ErrInternal{Message: "failed to hash password", Err: err}
	}

	// Create user
	user := &models.User{
		Email:        req.Email,
		PasswordHash: passwordHash,
		FullName:     req.FullName,
		Role:         "user", // Default role
	}

	if err := s.userRepo.Create(ctx, user); err != nil {
		return nil, nil, &errors.ErrInternal{Message: "failed to create user", Err: err}
	}

	// Generate tokens
	tokenPair, err := s.jwtService.GenerateTokenPair(user.ID, user.Email, user.Role)
	if err != nil {
		return nil, nil, &errors.ErrInternal{Message: "failed to generate tokens", Err: err}
	}

	return user.ToResponse(), tokenPair, nil
}

// Login authenticates user and returns tokens
func (s *UserService) Login(ctx context.Context, req *models.UserLoginRequest) (*models.UserResponse, *utils.TokenPair, error) {
	// Get user by email
	user, err := s.userRepo.GetByEmail(ctx, req.Email)
	if err != nil {
		return nil, nil, &errors.ErrInternal{Message: "failed to get user", Err: err}
	}
	if user == nil {
		return nil, nil, &errors.ErrUnauthorized{Message: "invalid email or password"}
	}

	// Verify password
	if !utils.CheckPassword(req.Password, user.PasswordHash) {
		return nil, nil, &errors.ErrUnauthorized{Message: "invalid email or password"}
	}

	// Generate tokens
	tokenPair, err := s.jwtService.GenerateTokenPair(user.ID, user.Email, user.Role)
	if err != nil {
		return nil, nil, &errors.ErrInternal{Message: "failed to generate tokens", Err: err}
	}

	return user.ToResponse(), tokenPair, nil
}

// GetMe retrieves current user information
func (s *UserService) GetMe(ctx context.Context, userID uuid.UUID) (*models.UserResponse, error) {
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, &errors.ErrInternal{Message: "failed to get user", Err: err}
	}
	if user == nil {
		return nil, &errors.ErrNotFound{Resource: "user", ID: userID.String()}
	}

	return user.ToResponse(), nil
}

// RefreshToken creates new access token from refresh token
func (s *UserService) RefreshToken(ctx context.Context, refreshToken string) (*utils.TokenPair, error) {
	// Validate refresh token
	claims, err := s.jwtService.ValidateToken(refreshToken)
	if err != nil {
		return nil, &errors.ErrUnauthorized{Message: "invalid refresh token"}
	}

	// Get user to ensure user still exists
	user, err := s.userRepo.GetByID(ctx, claims.UserID)
	if err != nil {
		return nil, &errors.ErrInternal{Message: "failed to get user", Err: err}
	}
	if user == nil {
		return nil, &errors.ErrNotFound{Resource: "user", ID: claims.UserID.String()}
	}

	// Generate new token pair
	tokenPair, err := s.jwtService.GenerateTokenPair(user.ID, user.Email, user.Role)
	if err != nil {
		return nil, &errors.ErrInternal{Message: "failed to generate tokens", Err: err}
	}

	return tokenPair, nil
}
