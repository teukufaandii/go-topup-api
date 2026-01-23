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

var (
	ErrEmailExists        = errors.New("email already registered")
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrUserNotFound       = errors.New("user not found")
	ErrRoleNotFound       = errors.New("default role not found")
)

type AuthService interface {
	Register(ctx context.Context, req *request.RegisterRequest) (*response.AuthResponse, error)
	Login(ctx context.Context, req *request.LoginRequest) (*response.AuthResponse, error)
	RefreshToken(ctx context.Context, refreshToken string) (*response.AuthResponse, error)
	GetProfile(ctx context.Context, userID uuid.UUID) (*response.UserResponse, error)
	UpdateProfile(ctx context.Context, userID uuid.UUID, req *request.UpdateProfileRequest) (*response.UserResponse, error)
	ChangePassword(ctx context.Context, userID uuid.UUID, req *request.ChangePasswordRequest) error
	Logout(ctx context.Context, userID uuid.UUID, refreshToken string) error
	ForgotPassword(ctx context.Context, email string) error
	FetchMyRole(ctx context.Context, userID uuid.UUID) (*response.RoleResponse, error)
}

type authService struct {
	userRepo  repository.UserRepository
	tokenRepo repository.TokenRepository
	jwtSecret string
}

func NewAuthService(userRepo repository.UserRepository, tokenRepo repository.TokenRepository, jwtSecret string) AuthService {
	return &authService{
		userRepo:  userRepo,
		tokenRepo: tokenRepo,
		jwtSecret: jwtSecret,
	}
}

func (s *authService) Register(ctx context.Context, req *request.RegisterRequest) (*response.AuthResponse, error) {
	exists, _ := s.userRepo.ExistsByEmail(ctx, req.Email)
	if exists {
		return nil, ErrEmailExists
	}

	role, err := s.userRepo.FindRoleByCode(ctx, "user")
	if err != nil {
		return nil, ErrRoleNotFound
	}

	hashedPassword, err := utils.HashPassword(req.Password)
	if err != nil {
		return nil, errors.New("failed to hash password")
	}

	user := &models.User{
		Name:     req.FullName,
		Email:    req.Email,
		Phone:    req.Phone,
		Password: hashedPassword,
		Status:   models.UserStatusActive,
		RoleID:   role.ID,
		Role:     *role,
	}

	if err := s.userRepo.Create(ctx, user); err != nil {
		return nil, errors.New("failed to create user")
	}

	return s.generateTokens(ctx, user)
}

func (s *authService) Login(ctx context.Context, req *request.LoginRequest) (*response.AuthResponse, error) {
	user, err := s.userRepo.FindByEmail(ctx, req.Email)
	if err != nil {
		return nil, ErrInvalidCredentials
	}

	if user.Status != models.UserStatusActive {
		return nil, errors.New("account is not active")
	}

	if !utils.CheckPassword(req.Password, user.Password) {
		return nil, ErrInvalidCredentials
	}

	return s.generateTokens(ctx, user)
}

func (s *authService) RefreshToken(ctx context.Context, refreshToken string) (*response.AuthResponse, error) {
	claims, err := jwt.ValidateToken(refreshToken, s.jwtSecret)
	if err != nil {
		return nil, errors.New("invalid refresh token")
	}

	exists, err := s.tokenRepo.ExistByToken(ctx, refreshToken)
    if err != nil || !exists {
        return nil, errors.New("token has been revoked or invalid")
    }

	user, err := s.userRepo.FindById(ctx, claims.UserID)
	if err != nil {
		return nil, errors.New("user not found")
	}

	if user.Status != models.UserStatusActive {
		return nil, errors.New("account is not active")
	}

	return s.generateTokens(ctx, user)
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

	if !utils.CheckPassword(req.CurrentPassword, user.Password) {
		return errors.New("incorrect current password")
	}

	hashedPassword, err := utils.HashPassword(req.NewPassword)
	if err != nil {
		return errors.New("failed to hash password")
	}

	user.Password = hashedPassword
	return s.userRepo.Update(ctx, user)
}

func (s *authService) Logout(ctx context.Context, userID uuid.UUID, refreshToken string) error {
	err := s.tokenRepo.DeleteByToken(ctx, refreshToken)
    if err != nil {
        return errors.New("failed to logout")
    }
    return nil
}

func (s *authService) ForgotPassword(ctx context.Context, email string) error {
	return nil
}

func (s *authService) generateTokens(ctx context.Context, user *models.User) (*response.AuthResponse, error) {
	accessToken, err := jwt.GenerateToken(user.ID, user.Email, user.Role.Code, s.jwtSecret, 15*time.Minute)
	if err != nil {
		return nil, errors.New("failed to generate access token")
	}

	refreshToken, err := jwt.GenerateToken(user.ID, user.Email, user.Role.Code, s.jwtSecret, 7*24*time.Hour)
	if err != nil {
		return nil, errors.New("failed to generate refresh token")
	}

	userToken := &models.UserToken{
		UserID:       user.ID,
		RefreshToken: refreshToken,
		ExpiresAt:    time.Now().Add(7 * 24 * time.Hour),
	}

	if err := s.tokenRepo.Create(ctx, userToken); err != nil {
		return nil, errors.New("failed to create user token")
	}

	return &response.AuthResponse{
		User:         *response.ToUserResponse(user),
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresAt:    time.Now().Add(15 * time.Minute).Unix(),
	}, nil
}

func (s *authService) FetchMyRole(ctx context.Context, userID uuid.UUID) (*response.RoleResponse, error) {
	user, err := s.userRepo.FindById(ctx, userID)
	if err != nil {
		return nil, ErrUserNotFound
	}

	return &response.RoleResponse{
		ID:     user.Role.ID,
		UserID: user.ID,
		Code:   user.Role.Code,
	}, nil
}
