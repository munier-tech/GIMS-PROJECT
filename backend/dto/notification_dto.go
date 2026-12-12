package dto

type NotificationListQuery struct {
	Page       int   `form:"page,default=1"`
	Limit      int   `form:"limit,default=10"`
	UnreadOnly *bool `form:"unread_only"`
}

type NotificationResponse struct {
	ID         uint   `json:"id"`
	UserID     uint   `json:"user_id"`
	Title      string `json:"title"`
	Message    string `json:"message"`
	Type       string `json:"type"`
	EntityType string `json:"entity_type"`
	EntityID   uint   `json:"entity_id"`
	IsRead     bool   `json:"is_read"`
	CreatedAt  string `json:"created_at"`
	UpdatedAt  string `json:"updated_at"`
}
