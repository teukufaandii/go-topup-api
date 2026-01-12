package response

// PaginatedResponse represents paginated API response
type PaginatedResponse struct {
    Data       interface{} `json:"data"`
    Pagination Pagination  `json:"pagination"`
}

// Pagination represents pagination metadata
type Pagination struct {
    Page       int   `json:"page"`
    Limit      int   `json:"limit"`
    TotalItems int64 `json:"total_items"`
    TotalPages int   `json:"total_pages"`
    HasNext    bool  `json:"has_next"`
    HasPrev    bool  `json:"has_prev"`
}

// NewPaginatedResponse creates a new paginated response
func NewPaginatedResponse(data interface{}, page, limit int, total int64) *PaginatedResponse {
    totalPages := int(total) / limit
    if int(total)%limit != 0 {
        totalPages++
    }
    
    return &PaginatedResponse{
        Data: data,
        Pagination: Pagination{
            Page:       page,
            Limit:      limit,
            TotalItems: total,
            TotalPages: totalPages,
            HasNext:    page < totalPages,
            HasPrev:    page > 1,
        },
    }
}

// SuccessResponse represents successful API response
type SuccessResponse struct {
    Success bool        `json:"success"`
    Message string      `json:"message"`
    Data    interface{} `json:"data,omitempty"`
}

// ErrorResponse represents error API response
type ErrorResponse struct {
    Success bool   `json:"success"`
    Message string `json:"message"`
    Error   string `json:"error,omitempty"`
    Code    string `json:"code,omitempty"`
}

// ValidationErrorResponse represents validation error
type ValidationErrorResponse struct {
    Success bool              `json:"success"`
    Message string            `json:"message"`
    Errors  map[string]string `json:"errors"`
}