package handlers

import (
	"topup-api/internal/dto/request"
	"topup-api/internal/middlewares"
	"topup-api/internal/services"
	"topup-api/pkg/utils"
	"topup-api/pkg/validator"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	authService services.AuthService
}

func NewAuthHandler(authService services.AuthService) *AuthHandler {
	return &AuthHandler{authService: authService}
}

// Register godoc
// @Summary Register new user
// @Description Create a new user account
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body request.RegisterRequest true "Registration data"
// @Success 201 {object} response.AuthResponse
// @Failure 400 {object} utils.ErrorResponse
// @Failure 409 {object} utils.ErrorResponse
// @Router /auth/register [post]
func (h *AuthHandler) Register(c *gin.Context) {
	var req request.RegisterRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "Invalid request body")
		return
	}

	if err := validator.Validate(req); err != nil {
		utils.ValidationError(c, err)
		return
	}

	result, err := h.authService.Register(c.Request.Context(), &req)
	if err != nil {
		if err == services.ErrEmailExists {
			utils.Conflict(c, "Email already registered")
			return
		}
		utils.InternalError(c, err.Error())
		return
	}

	utils.Created(c, result)
}

// Login godoc
// @Summary User login
// @Description Authenticate user and return JWT tokens
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body request.LoginRequest true "Login credentials"
// @Success 200 {object} response.AuthResponse
// @Failure 400 {object} utils.ErrorResponse
// @Failure 401 {object} utils.ErrorResponse
// @Router /auth/login [post]
func (h *AuthHandler) Login(c *gin.Context) {
	var req request.LoginRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "Invalid request body")
		return
	}

	if err := validator.Validate(req); err != nil {
		utils.ValidationError(c, err)
		return
	}

	result, err := h.authService.Login(c.Request.Context(), &req)
	if err != nil {
		if err == services.ErrInvalidCredentials {
			utils.Unauthorized(c, "Invalid email or password")
			return
		}
		utils.InternalError(c, err.Error())
		return
	}

	utils.Success(c, result)
}

// RefreshToken godoc
// @Summary Refresh JWT token
// @Description Get new access token using refresh token
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body request.RefreshTokenRequest true "Refresh token"
// @Success 200 {object} response.TokenResponse
// @Failure 401 {object} utils.ErrorResponse
// @Router /auth/refresh [post]
func (h *AuthHandler) RefreshToken(c *gin.Context) {
	var req request.RefreshTokenRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "Invalid request body")
		return
	}

	result, err := h.authService.RefreshToken(c.Request.Context(), req.RefreshToken)
	if err != nil {
		utils.Unauthorized(c, "Invalid or expired refresh token")
		return
	}

	utils.Success(c, result)
}

// GetProfile godoc
// @Summary Get user profile
// @Description Get current user's profile
// @Tags Auth
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} response.UserResponse
// @Failure 401 {object} utils.ErrorResponse
// @Router /me [get]
func (h *AuthHandler) GetProfile(c *gin.Context) {
	userUUID, ok := middlewares.GetUserID(c)
	if !ok {
		c.JSON(401, utils.ErrorResponse{
			Success: false,
			Error:   "Unauthorized: Invalid User Context",
			Code:    "UNAUTHORIZED",
		})
		return
	}

	user, err := h.authService.GetProfile(c.Request.Context(), userUUID)
	if err != nil {
		utils.NotFound(c, "User not found")
		return
	}

	utils.Success(c, user)
}

// UpdateProfile godoc
// @Summary Update user profile
// @Description Update current user's profile
// @Tags Auth
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body request.UpdateProfileRequest true "Profile data"
// @Success 200 {object} response.UserResponse
// @Failure 400 {object} utils.ErrorResponse
// @Router /me [put]
func (h *AuthHandler) UpdateProfile(c *gin.Context) {
	userUUID, ok := middlewares.GetUserID(c)
	if !ok {
		c.JSON(401, utils.ErrorResponse{
			Success: false,
			Error:   "Unauthorized: Invalid User Context",
			Code:    "UNAUTHORIZED",
		})
		return
	}

	var req request.UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "Invalid request body")
		return
	}

	user, err := h.authService.UpdateProfile(c.Request.Context(), userUUID, &req)
	if err != nil {
		utils.InternalError(c, err.Error())
		return
	}

	utils.Success(c, user)
}

// ChangePassword godoc
// @Summary Change user password
// @Description Change current user's password
// @Tags Auth
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body request.ChangePasswordRequest true "Password data"
// @Success 200 {object} utils.SuccessResponse
// @Failure 400 {object} utils.ErrorResponse
// @Router /auth/change-password [post]
func (h *AuthHandler) ChangePassword(c *gin.Context) {
	userUUID, ok := middlewares.GetUserID(c)
	if !ok {
		c.JSON(401, utils.ErrorResponse{
			Success: false,
			Error:   "Unauthorized: Invalid User Context",
			Code:    "UNAUTHORIZED",
		})
		return
	}

	var req request.ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "Invalid request body")
		return
	}

	if err := validator.Validate(req); err != nil {
		utils.ValidationError(c, err)
		return
	}

	if err := h.authService.ChangePassword(c.Request.Context(), userUUID, &req); err != nil {
		if err == services.ErrUserNotFound {
			utils.NotFound(c, "User not found")
			return
		}
		utils.InternalError(c, err.Error())
		return
	}

	utils.Success(c, gin.H{
		"message": "Password changed successfully",
	})
}

// Logout godoc
// @Summary Logout user
// @Description Logout current user
// @Tags Auth
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} utils.SuccessResponse
// @Router /auth/logout [post]
func (h *AuthHandler) Logout(c *gin.Context) {
    userUUID, ok := middlewares.GetUserID(c)
    if !ok {
        c.JSON(401, utils.ErrorResponse{
            Success: false,
            Error:   "Unauthorized: Invalid User Context",
            Code:    "UNAUTHORIZED",
        })
        return
    }

    var req request.LogoutRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        utils.BadRequest(c, "Refresh token is required")
        return
    }

    if err := h.authService.Logout(c.Request.Context(), userUUID, req.RefreshToken); err != nil {
        utils.InternalError(c, err.Error())
        return
    }

    utils.Success(c, gin.H{
        "message": "Logged out successfully",
    })
}
// ForgotPassword godoc
// @Description Send password reset email
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body request.ForgotPasswordRequest true "Email"
// @Success 200 {object} utils.SuccessResponse
// @Router /auth/forgot-password [post]
func (h *AuthHandler) ForgotPassword(c *gin.Context) {
	var req request.ForgotPasswordRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "Invalid request body")
		return
	}

	// Always return success to prevent email enumeration
	_ = h.authService.ForgotPassword(c.Request.Context(), req.Email)

	utils.Success(c, gin.H{
		"message": "If your email exists in our system, you will receive a reset link",
	})
}

func (h *AuthHandler) FetchMyRole(c *gin.Context) {
    userUUID, ok := middlewares.GetUserID(c)
    if !ok {
        c.JSON(401, utils.ErrorResponse{
            Success: false,
            Error:   "Unauthorized: Invalid User Context",
            Code:    "UNAUTHORIZED",
        })
        return
    }

    role, err := h.authService.FetchMyRole(c.Request.Context(), userUUID)
    if err != nil {
        utils.InternalError(c, err.Error())
        return
    }

    utils.Success(c, role)
}
