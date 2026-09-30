package resume

import "resume_builder/internal/resume/models"

type Repository interface {
	Create(resume *models.Resume) error
	FindByID(id string, userID uint) (*models.Resume, error)
	FindAllByUser(userID uint) ([]models.Resume, error)
	Update(resume *models.Resume) error
	Delete(id string, userID uint) error
}

type Service interface {
	GetResumes(userID uint) ([]models.ResumeResponse, error)
	GetResumeByID(id string, userID uint) (*models.ResumeResponse, error)
	CreateResume(userID uint, req *models.CreateResumeRequest) (*models.ResumeResponse, error)
	UpdateResume(id string, userID uint, req *models.UpdateResumeRequest) (*models.ResumeResponse, error)
	DeleteResume(id string, userID uint) error
	DuplicateResume(id string, userID uint) (*models.ResumeResponse, error)
}
