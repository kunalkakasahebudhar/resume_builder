package resume

import (
	"resume_builder/internal/resume/models"

	"gorm.io/gorm"
)

type repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &repository{db: db}
}

func (r *repository) Create(resume *models.Resume) error {
	return r.db.Create(resume).Error
}

func (r *repository) FindByID(id string, userID uint) (*models.Resume, error) {
	var resume models.Resume
	err := r.db.Where("id = ? AND user_id = ?", id, userID).First(&resume).Error
	return &resume, err
}

func (r *repository) FindAllByUser(userID uint) ([]models.Resume, error) {
	var resumes []models.Resume
	err := r.db.Where("user_id = ?", userID).Order("updated_at DESC").Find(&resumes).Error
	return resumes, err
}

func (r *repository) Update(resume *models.Resume) error {
	return r.db.Save(resume).Error
}

func (r *repository) Delete(id string, userID uint) error {
	return r.db.Where("id = ? AND user_id = ?", id, userID).Delete(&models.Resume{}).Error
}
