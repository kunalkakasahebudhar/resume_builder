package migrations

import (
	authmodels "resume_builder/internal/auth/models"
	resumemodels "resume_builder/internal/resume/models"

	"gorm.io/gorm"
)

func Migrate(db *gorm.DB) error {
	return db.AutoMigrate(
		&authmodels.User{},
		&authmodels.UserOTP{},
		&resumemodels.Resume{},
	)
}
