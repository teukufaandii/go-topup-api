package request

type AddGameRequest struct {
	Name        string `json:"name" binding:"required"`
	Code        string `json:"code" binding:"required,alphanum"`
	Publisher   string `json:"publisher" binding:"required"`
	Category    string `json:"category" binding:"required"`
	Description string `json:"description"`
	IconURL     string `json:"icon_url" binding:"required,url"`
	BannerURL   string `json:"banner_url" binding:"required,url"`
	Status      string `json:"status" binding:"omitempty,oneof=active inactive"`
	SortOrder   int    `json:"sort_order" binding:"omitempty,min=0"`

	InputFields []GameInputFieldRequest `json:"input_fields" binding:"required,dive"`
}

type GameInputFieldRequest struct {
	Name        string                    `json:"name" binding:"required"`
	Label       string                    `json:"label" binding:"required"`
	Type        string                    `json:"type" binding:"required,oneof=text number select"`
	Placeholder string                    `json:"placeholder"`
	Required    bool                      `json:"required"`
	Options     []InputFieldOptionRequest `json:"options" binding:"dive"`
}

type InputFieldOptionRequest struct {
	Value string `json:"value" binding:"required"`
	Label string `json:"label" binding:"required"`
}
