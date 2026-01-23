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

func (h *AdminHandler) GetAdminStats(c *gin.Context) {
	stats, err := h.adminService.GetAdminStats(c.Request.Context())
	if err != nil {
		utils.InternalError(c, "Failed to get admin stats: "+err.Error())
		return
	}

	utils.Success(c, stats)
}

func (h *AdminHandler) GetAllTransactions(c *gin.Context) {
	transactions, err := h.adminService.GetAllTransactions(c.Request.Context())
	if err != nil {
		utils.InternalError(c, "Failed to get transactions: "+err.Error())
		return
	}

	if transactions == nil {
		utils.Success(c, "No Transactions")
		return
	}

	utils.Success(c, transactions)
}

func (h *AdminHandler) AddGameCategory(c *gin.Context) {
	var req request.AddGameCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "Invalid request body")
		return
	}

	if err := h.adminService.AddGameCategory(c.Request.Context(), req); err != nil {
		utils.InternalError(c, err.Error())
		return
	}

	utils.Created(c, "Category created successfully")
}

func (h *AdminHandler) UpdateGameCategory(c *gin.Context) {
	idParam := c.Param("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		utils.BadRequest(c, "Invalid UUID format")
		return
	}

	var req request.AddGameCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "Invalid request body")
		return
	}

	if err := h.adminService.UpdateGameCategory(c.Request.Context(), id, req); err != nil {
		utils.InternalError(c, err.Error())
		return
	}

	utils.Success(c, "Category updated successfully")
}

func (h *AdminHandler) DeleteGameCategory(c *gin.Context) {
	idParam := c.Param("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		utils.BadRequest(c, "Invalid UUID format")
		return
	}

	if err := h.adminService.DeleteGameCategory(c.Request.Context(), id); err != nil {
		utils.InternalError(c, err.Error())
		return
	}

	utils.Success(c, "Category deleted successfully")
}

func (h *AdminHandler) AddRole(c *gin.Context) {
	var req request.AddRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "Invalid request body")
		return
	}

	if err := h.adminService.AddRole(c.Request.Context(), req); err != nil {
		utils.InternalError(c, err.Error())
		return
	}

	utils.Created(c, "Role created successfully")
}

func (h *AdminHandler) UpdateRole(c *gin.Context) {
	idParam := c.Param("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		utils.BadRequest(c, "Invalid UUID format")
		return
	}

	var req request.AddRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "Invalid request body")
		return
	}

	if err := h.adminService.UpdateRole(c.Request.Context(), id, req); err != nil {
		utils.InternalError(c, err.Error())
		return
	}

	utils.Success(c, "Role updated successfully")
}

func (h *AdminHandler) DeleteRole(c *gin.Context) {
	idParam := c.Param("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		utils.BadRequest(c, "Invalid UUID format")
		return
	}

	if err := h.adminService.DeleteRole(c.Request.Context(), id); err != nil {
		utils.InternalError(c, err.Error())
		return
	}

	utils.Success(c, "Role deleted successfully")
}

func (h *AdminHandler) UpdateTransactionStatus(c *gin.Context) {
	idParam := c.Param("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		utils.BadRequest(c, "Invalid UUID format")
		return
	}

	var req request.UpdateTransactionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "Invalid request body")
		return
	}

	if err := h.adminService.UpdateTransactionStatus(c.Request.Context(), id, req.Status); err != nil {
		if err == services.ErrTransactionNotFound {
			utils.NotFound(c, "Transaction not found")
			return
		}
		utils.InternalError(c, err.Error())
		return
	}

	utils.Success(c, gin.H{"message": "Transaction status updated successfully"})
}

func (h *AdminHandler) AddProduct(c *gin.Context) {
    if err := c.Request.ParseMultipartForm(10 << 20); err != nil {
        utils.BadRequest(c, "File too large or invalid format")
        return
    }

    gameIDStr := c.PostForm("game_id")
    gameID, err := uuid.Parse(gameIDStr)
    if err != nil {
        utils.BadRequest(c, "Invalid Game ID")
        return
    }

    sku := c.PostForm("sku")
    name := c.PostForm("name")
    description := c.PostForm("description")
    providerCode := c.PostForm("provider_code")
    providerSKU := c.PostForm("provider_sku")
    status := c.PostForm("status")

    denominationStr := c.PostForm("denomination")
    denomination, _ := strconv.Atoi(denominationStr)

    priceStr := c.PostForm("price")
    price, _ := strconv.ParseFloat(priceStr, 64)

    originalPriceStr := c.PostForm("original_price")
    originalPrice, _ := strconv.ParseFloat(originalPriceStr, 64)

    sortOrderStr := c.PostForm("sort_order")
    sortOrder, _ := strconv.Atoi(sortOrderStr)

    if sku == "" || name == "" || price <= 0 {
        utils.BadRequest(c, "SKU, Name, and Price are required")
        return
    }

    var iconUrl string
    iconFile, err := c.FormFile("icon_file")
    if err == nil {
        iconUrl, err = h.imageKit.UploadFile(c.Request.Context(), iconFile, sku+"_icon", "/products")
        if err != nil {
            utils.InternalError(c, "Failed to upload icon: "+err.Error())
            return
        }
    }

    req := request.AddProductRequest{
        GameID:        gameID,
        SKU:           sku,
        Name:          name,
        Description:   description,
        Denomination:  denomination,
        Price:         price,
        OriginalPrice: originalPrice,
        Status:        status,
        SortOrder:     sortOrder,
        ProviderCode:  providerCode,
        ProviderSKU:   providerSKU,
        IconURL:       iconUrl,
    }

    if err := h.adminService.AddProduct(c.Request.Context(), req); err != nil {
        utils.InternalError(c, "Failed to add product: "+err.Error())
        return
    }

    utils.Created(c, "Product added successfully")
}

func (h *AdminHandler) UpdateProduct(c *gin.Context) {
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

    gameIDStr := c.PostForm("game_id")
    gameID, _ := uuid.Parse(gameIDStr) 

    sku := c.PostForm("sku")
    name := c.PostForm("name")
    description := c.PostForm("description")
    providerCode := c.PostForm("provider_code")
    providerSKU := c.PostForm("provider_sku")
    status := c.PostForm("status")

    denominationStr := c.PostForm("denomination")
    denomination, _ := strconv.Atoi(denominationStr)

    priceStr := c.PostForm("price")
    price, _ := strconv.ParseFloat(priceStr, 64)

    originalPriceStr := c.PostForm("original_price")
    originalPrice, _ := strconv.ParseFloat(originalPriceStr, 64)

    sortOrderStr := c.PostForm("sort_order")
    sortOrder, _ := strconv.Atoi(sortOrderStr)

    var iconUrl string
    iconFile, err := c.FormFile("icon_file")
    if err == nil {
        uploadName := sku
        if uploadName == "" {
            uploadName = id.String()
        }
        iconUrl, err = h.imageKit.UploadFile(c.Request.Context(), iconFile, uploadName+"_icon", "/products")
        if err != nil {
            utils.InternalError(c, "Failed to upload new icon: "+err.Error())
            return
        }
    }

    req := request.AddProductRequest{
        GameID:        gameID,
        SKU:           sku,
        Name:          name,
        Description:   description,
        Denomination:  denomination,
        Price:         price,
        OriginalPrice: originalPrice,
        Status:        status,
        SortOrder:     sortOrder,
        ProviderCode:  providerCode,
        ProviderSKU:   providerSKU,
        IconURL:       iconUrl,
    }

    if err := h.adminService.UpdateProduct(c.Request.Context(), id, req); err != nil {
        utils.InternalError(c, "Failed to update product: "+err.Error())
        return
    }

    utils.Success(c, "Product updated successfully")
}

func (h *AdminHandler) DeleteProduct(c *gin.Context) {
    idParam := c.Param("id")
    id, err := uuid.Parse(idParam)
    if err != nil {
        utils.BadRequest(c, "Invalid UUID format")
        return
    }

    if err := h.adminService.DeleteProduct(c.Request.Context(), id); err != nil {
        utils.InternalError(c, "Failed to delete product: "+err.Error())
        return
    }

    utils.Success(c, "Product deleted successfully")
}

func (h *AdminHandler) GetAllProducts(c *gin.Context) {
    products, err := h.adminService.GetAllProducts(c.Request.Context())
    if err != nil {
        utils.InternalError(c, "Failed to get products: "+err.Error())
        return
    }
    
    if products == nil {
        utils.Success(c, []interface{}{})
        return
    }

    utils.Success(c, products)
}