package models

import (
	"time"

	"gorm.io/gorm"
)

type Resume struct {
	ID                   string         `gorm:"type:varchar(36);primaryKey" json:"id"`
	UserID               uint           `gorm:"not null;index" json:"user_id"`
	Title                string         `gorm:"size:200;not null" json:"title"`
	TemplateID           string         `gorm:"size:50;default:'ats_classic'" json:"template_id"`
	Status               string         `gorm:"size:20;default:'draft'" json:"status"`
	AtsScore             int            `gorm:"default:75" json:"ats_score"`
	CompletionPercentage int            `gorm:"default:0" json:"completion_percentage"`
	Summary              string         `gorm:"type:text" json:"summary"`
	CreatedAt            time.Time      `json:"created_at"`
	UpdatedAt            time.Time      `json:"updated_at"`
	DeletedAt            gorm.DeletedAt `gorm:"index" json:"-"`
}

func (Resume) TableName() string { return "resumes" }
