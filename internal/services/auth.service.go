package services

import (
	"context"
	"errors"
	"time"
	"topup-api/internal/dto/request"
	"topup-api/internal/dto/response"
	"topup-api/internal/models"
	"topup-api/internal/repository"
	"topup-api/pkg/jwt"
	"topup-api/pkg/utils"

	"github.com/google/uuid"
)

// Custom errors
var (
	ErrEmailExists        = errors.New("email already registered")
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrUserNotFound       = errors.New("user not found")
)

type AuthService interface {
	Register(ctx context.Context, req *request.RegisterRequest) (*response.AuthResponse, error)
	Login(ctx context.Context, req *request.LoginRequest) (*response.AuthResponse, error)
	RefreshToken(ctx context.Context, refreshToken string) (*response.AuthResponse, error)
	GetProfile(ctx context.Context, userID uuid.UUID) (*response.UserResponse, error)
	UpdateProfile(ctx context.Context, userID uuid.UUID, req *request.UpdateProfileRequest) (*response.UserResponse, error)
	ChangePassword(ctx context.Context, userID uuid.UUID, req *request.ChangePasswordRequest) error
	Logout(ctx context.Context, userID uuid.UUID) error
	ForgotPassword(ctx context.Context, email string) error
}

type authService struct {
	userRepo  repository.UserRepository
	jwtSecret string
}

func NewAuthService(userRepo repository.UserRepository, jwtSecret string) AuthService {
	return &authService{
		userRepo:  userRepo,
		jwtSecret: jwtSecret,
	}
}

func (s *authService) Register(ctx context.Context, req *request.RegisterRequest) (*response.AuthResponse, error) {
	existingUser, _ := s.userRepo.FindByEmail(ctx, req.Email)
	if existingUser != nil {
		return nil, ErrEmailExists
	}

	// Hash password
	hashedPassword, err := utils.HashPassword(req.Password)
	if err != nil {
		return nil, errors.New("failed to hash password")
	}

	// Create user
	user := &models.User{
		Name:     req.FullName,
		Email:    req.Email,
		Phone:    req.Phone,
		Password: hashedPassword,
		Status:   models.UserStatusActive,
	}

	if err := s.userRepo.Create(ctx, user); err != nil {
		return nil, errors.New("failed to create user")
	}

	return s.generateTokens(user)
}

func (s *authService) Login(ctx context.Context, req *request.LoginRequest) (*response.AuthResponse, error) {
	// Find user by email
	user, err := s.userRepo.FindByEmail(ctx, req.Email)
	if err != nil {
		return nil, ErrInvalidCredentials
	}

	// Check user status
	if user.Status != models.UserStatusActive {
		return nil, errors.New("account is not active")
	}

	// Verify password
	if !utils.CheckPassword(req.Password, user.Password) {
		return nil, ErrInvalidCredentials
	}

	// Generate tokens
	return s.generateTokens(user)
}

func (s *authService) RefreshToken(ctx context.Context, refreshToken string) (*response.AuthResponse, error) {
	// Validate refresh token
	claims, err := jwt.ValidateToken(refreshToken, s.jwtSecret)
	if err != nil {
		return nil, errors.New("invalid refresh token")
	}

	// Get user
	user, err := s.userRepo.FindById(ctx, claims.UserID)
	if err != nil {
		return nil, errors.New("user not found")
	}

	// Generate new tokens
	return s.generateTokens(user)
}

func (s *authService) GetProfile(ctx context.Context, userID uuid.UUID) (*response.UserResponse, error) {
	user, err := s.userRepo.FindById(ctx, userID)
	if err != nil {
		return nil, ErrUserNotFound
	}

	return response.ToUserResponse(user), nil
}

func (s *authService) UpdateProfile(ctx context.Context, userID uuid.UUID, req *request.UpdateProfileRequest) (*response.UserResponse, error) {
	user, err := s.userRepo.FindById(ctx, userID)
	if err != nil {
		return nil, ErrUserNotFound
	}

	// Update fields
	if req.FullName != "" {
		user.Name = req.FullName
	}
	if req.Phone != "" {
		user.Phone = req.Phone
	}

	if err := s.userRepo.Update(ctx, user); err != nil {
		return nil, errors.New("failed to update profile")
	}

	return response.ToUserResponse(user), nil
}

func (s *authService) ChangePassword(ctx context.Context, userID uuid.UUID, req *request.ChangePasswordRequest) error {
	user, err := s.userRepo.FindById(ctx, userID)
	if err != nil {
		return ErrUserNotFound
	}

	// Verify old password
	if !utils.CheckPassword(req.CurrentPassword, user.Password) {
		return errors.New("incorrect current password")
	}

	// Hash new password
	hashedPassword, err := utils.HashPassword(req.NewPassword)
	if err != nil {
		return errors.New("failed to hash password")
	}

	user.Password = hashedPassword
	return s.userRepo.Update(ctx, user)
}

func (s *authService) Logout(ctx context.Context, userID uuid.UUID) error {
	_, err := s.userRepo.FindById(ctx, userID)
	if err != nil {
		return ErrUserNotFound
	}

	return nil
}

func (s *authService) generateTokens(user *models.User) (*response.AuthResponse, error) {
	// Generate access token (15 minutes)
	accessToken, err := jwt.GenerateToken(user.ID, user.Email, string(user.Role), s.jwtSecret, 15*time.Minute)
	if err != nil {
		return nil, errors.New("failed to generate access token")
	}

	// Generate refresh token (7 days)
	refreshToken, err := jwt.GenerateToken(user.ID, user.Email, string(user.Role), s.jwtSecret, 7*24*time.Hour)
	if err != nil {
		return nil, errors.New("failed to generate refresh token")
	}

	return &response.AuthResponse{
		User:         *response.ToUserResponse(user),
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresAt:    time.Now().Add(15 * time.Minute).Unix(),
	}, nil
}

func (s *authService) ForgotPassword(ctx context.Context, email string) error {
	// Find user by email
	user, err := s.userRepo.FindByEmail(ctx, email)
	if err != nil {
		// Don't return error to prevent email enumeration
		return nil
	}

	// Generate reset token (simplified - in real app, store in DB with expiry)
	resetToken, err := jwt.GenerateToken(user.ID, user.Email, string(user.Role), s.jwtSecret, 1*time.Hour)
	if err != nil {
		return err
	}

	// TODO: Send email with reset link
	// For now, just log the token
	_ = resetToken

	return nil
}
