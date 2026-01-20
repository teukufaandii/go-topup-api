package handlers

import (
	"encoding/json"
	"strconv"
	"topup-api/internal/dto/request"
	"topup-api/internal/services"
	"topup-api/pkg/imagekit"
	"topup-api/pkg/utils"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type AdminHandler struct {
	adminService services.AdminService
	imageKit     *imagekit.ImageKitService
}

func NewAdminHandler(adminService services.AdminService, imageKit *imagekit.ImageKitService) *AdminHandler {
	return &AdminHandler{
		adminService: adminService,
		imageKit:     imageKit,
	}
}

func (h *AdminHandler) AddGame(c *gin.Context) {
	if err := c.Request.ParseMultipartForm(10 << 20); err != nil {
		utils.BadRequest(c, "File too large or invalid format")
		return
	}

	name := c.PostForm("name")
	code := c.PostForm("code")
	publisher := c.PostForm("publisher")
	category := c.PostForm("category")
	description := c.PostForm("description")
	status := c.PostForm("status")

	inputFieldsStr := c.PostForm("input_fields")
	var inputFields []request.GameInputFieldRequest
	if inputFieldsStr != "" {
		if err := json.Unmarshal([]byte(inputFieldsStr), &inputFields); err != nil {
			utils.BadRequest(c, "Invalid input_fields format (must be valid JSON string)")
			return
		}
	}

	if name == "" || code == "" || publisher == "" || category == "" || description == "" || status == "" {
		utils.BadRequest(c, "All fields are required")
		return
	}

	iconFile, err := c.FormFile("icon_file")
	if err != nil {
		utils.BadRequest(c, "Icon file is required")
		return
	}

	iconUrl, err := h.imageKit.UploadFile(c.Request.Context(), iconFile, code+"_icon", "/games")
	if err != nil {
		utils.InternalError(c, "Failed to upload icon: "+err.Error())
		return
	}

	bannerFile, err := c.FormFile("banner_file")
	if err != nil {
		utils.BadRequest(c, "Banner file is required")
		return
	}

	bannerUrl, err := h.imageKit.UploadFile(c.Request.Context(), bannerFile, code+"_banner", "/games")
	if err != nil {
		utils.InternalError(c, "Failed to upload banner: "+err.Error())
		return
	}

	sortOrder := 0

	req := request.AddGameRequest{
		Name:        name,
		Code:        code,
		Publisher:   publisher,
		Category:    category,
		Description: description,
		Status:      status,
		SortOrder:   sortOrder,
		InputFields: inputFields,
		IconURL:     iconUrl,
		BannerURL:   bannerUrl,
	}

	if err := h.adminService.AddGame(c.Request.Context(), req); err != nil {
		utils.InternalError(c, "Failed to add game: "+err.Error())
		return
	}

	data := map[string]interface{}{
		"name":        name,
		"code":        code,
		"publisher":   publisher,
		"category":    category,
		"description": description,
		"icon_url":    iconUrl,
		"banner_url":  bannerUrl,
	}

	utils.Success(c, data)
}

func (h *AdminHandler) UpdateGame(c *gin.Context) {
	idParam := c.Param("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		utils.BadRequest(c, "Invalid UUID format")
		return
	}

	if err := c.Request.ParseMultipartForm(10 << 20); err != nil {
		utils.BadRequest(c, "File too large or invalid format")
		return
	}

	name := c.PostForm("name")
	code := c.PostForm("code")
	publisher := c.PostForm("publisher")
	category := c.PostForm("category")
	description := c.PostForm("description")
	status := c.PostForm("status")

	sortOrderStr := c.PostForm("sort_order")
	sortOrder, _ := strconv.Atoi(sortOrderStr)

	inputFieldsStr := c.PostForm("input_fields")
	var inputFields []request.GameInputFieldRequest
	if inputFieldsStr != "" {
		if err := json.Unmarshal([]byte(inputFieldsStr), &inputFields); err != nil {
			utils.BadRequest(c, "Invalid input_fields format")
			return
		}
	}

	var iconUrl string
	iconFile, err := c.FormFile("icon_file")
	if err == nil {
		iconUrl, err = h.imageKit.UploadFile(c.Request.Context(), iconFile, code+"_icon", "/games")
		if err != nil {
			utils.InternalError(c, "Failed to upload new icon: "+err.Error())
			return
		}
	}

	var bannerUrl string
	bannerFile, err := c.FormFile("banner_file")
	if err == nil {
		bannerUrl, err = h.imageKit.UploadFile(c.Request.Context(), bannerFile, code+"_banner", "/games")
		if err != nil {
			utils.InternalError(c, "Failed to upload new banner: "+err.Error())
			return
		}
	}

	req := request.AddGameRequest{
		Name:        name,
		Code:        code,
		Publisher:   publisher,
		Category:    category,
		Description: description,
		Status:      status,
		SortOrder:   sortOrder,
		InputFields: inputFields,
		IconURL:     iconUrl,
		BannerURL:   bannerUrl,
	}

	if err := h.adminService.UpdateGame(c.Request.Context(), id, req); err != nil {
		utils.InternalError(c, "Failed to update game: "+err.Error())
		return
	}

	utils.Success(c, "Game updated successfully")
}

func (h *AdminHandler) DeleteGame(c *gin.Context) {
	idParam := c.Param("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		utils.BadRequest(c, "Invalid UUID format")
		return
	}

	if err := h.adminService.DeleteGame(c.Request.Context(), id); err != nil {
		utils.InternalError(c, "Failed to delete game: "+err.Error())
		return
	}

	utils.Success(c, "Game deleted successfully")
}
