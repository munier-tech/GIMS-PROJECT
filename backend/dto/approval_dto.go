package dto

type ApprovalActionRequest struct {
	Comment string `json:"comment" binding:"omitempty,max=1000"`
}

type ApprovalListQuery struct {
	Page   int    `form:"page,default=1"`
	Limit  int    `form:"limit,default=10"`
	Search string `form:"search"`
	Status string `form:"status"`
	Queue  string `form:"queue"`
}

type ApprovalResponse struct {
	ID         uint            `json:"id"`
	RecordID   uint            `json:"record_id"`
	Record     *RecordResponse `json:"record,omitempty"`
	ActorID    uint            `json:"actor_id"`
	Actor      *UserBasic      `json:"actor,omitempty"`
	Action     string          `json:"action"`
	FromStatus string          `json:"from_status"`
	ToStatus   string          `json:"to_status"`
	Comment    string          `json:"comment"`
	CreatedAt  string          `json:"created_at"`
}

type ApprovalDetailResponse struct {
	Record    *RecordResponse     `json:"record"`
	Approvals []*ApprovalResponse `json:"approvals"`
}
