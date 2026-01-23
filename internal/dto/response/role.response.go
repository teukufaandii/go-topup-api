package response

import "github.com/google/uuid"

type RoleResponse struct {
	ID     uuid.UUID `json:"id"`
	UserID uuid.UUID `json:"user_id"`
	Code   string    `json:"code"`
}
