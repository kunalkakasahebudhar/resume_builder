package models

type CreateResumeRequest struct {
	Title      string `json:"title" binding:"required,min=1,max=200"`
	TemplateID string `json:"template_id"`
}

type UpdateResumeRequest struct {
	Title      string `json:"title" binding:"omitempty,min=1,max=200"`
	TemplateID string `json:"template_id"`
	Status     string `json:"status" binding:"omitempty,oneof=draft completed"`
	Summary    string `json:"summary"`
}

type RenameResumeRequest struct {
	Title string `json:"title" binding:"required,min=1,max=200"`
}
