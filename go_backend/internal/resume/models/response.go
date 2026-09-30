package models

import "time"

type ResumeResponse struct {
	ID                   string    `json:"id"`
	Title                string    `json:"title"`
	TemplateID           string    `json:"template_id"`
	Status               string    `json:"status"`
	AtsScore             int       `json:"ats_score"`
	CompletionPercentage int       `json:"completion_percentage"`
	Summary              string    `json:"summary"`
	PersonalInfo         *struct{} `json:"personal_info"`
	Educations           []any     `json:"educations"`
	Skills               []any     `json:"skills"`
	Experiences          []any     `json:"experiences"`
	Projects             []any     `json:"projects"`
	Certifications       []any     `json:"certifications"`
	Achievements         []any     `json:"achievements"`
	Languages            []any     `json:"languages"`
	CreatedAt            time.Time `json:"created_at"`
	UpdatedAt            time.Time `json:"updated_at"`
}

func ToResumeResponse(r *Resume) ResumeResponse {
	return ResumeResponse{
		ID:                   r.ID,
		Title:                r.Title,
		TemplateID:           r.TemplateID,
		Status:               r.Status,
		AtsScore:             r.AtsScore,
		CompletionPercentage: r.CompletionPercentage,
		Summary:              r.Summary,
		PersonalInfo:         nil,
		Educations:           []any{},
		Skills:               []any{},
		Experiences:          []any{},
		Projects:             []any{},
		Certifications:       []any{},
		Achievements:         []any{},
		Languages:            []any{},
		CreatedAt:            r.CreatedAt,
		UpdatedAt:            r.UpdatedAt,
	}
}
