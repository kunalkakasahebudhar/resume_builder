package resume

import (
	"fmt"
	apperrors "resume_builder/common/errors"
	"resume_builder/internal/resume/models"
	"time"

	"github.com/google/uuid"
)

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
}

func (s *service) GetResumes(userID uint) ([]models.ResumeResponse, error) {
	resumes, err := s.repo.FindAllByUser(userID)
	if err != nil {
		return nil, apperrors.ErrInternalServer
	}
	resp := make([]models.ResumeResponse, len(resumes))
	for i, r := range resumes {
		resp[i] = models.ToResumeResponse(&r)
	}
	return resp, nil
}

func (s *service) GetResumeByID(id string, userID uint) (*models.ResumeResponse, error) {
	resume, err := s.repo.FindByID(id, userID)
	if err != nil {
		return nil, apperrors.ErrNotFound
	}
	resp := models.ToResumeResponse(resume)
	return &resp, nil
}

func (s *service) CreateResume(userID uint, req *models.CreateResumeRequest) (*models.ResumeResponse, error) {
	templateID := req.TemplateID
	if templateID == "" {
		templateID = "ats_classic"
	}
	resume := &models.Resume{
		ID:         uuid.NewString(),
		UserID:     userID,
		Title:      req.Title,
		TemplateID: templateID,
		Status:     "draft",
	}
	if err := s.repo.Create(resume); err != nil {
		return nil, apperrors.ErrInternalServer
	}
	resp := models.ToResumeResponse(resume)
	return &resp, nil
}

func (s *service) UpdateResume(id string, userID uint, req *models.UpdateResumeRequest) (*models.ResumeResponse, error) {
	resume, err := s.repo.FindByID(id, userID)
	if err != nil {
		return nil, apperrors.ErrNotFound
	}
	if req.Title != "" {
		resume.Title = req.Title
	}
	if req.TemplateID != "" {
		resume.TemplateID = req.TemplateID
	}
	if req.Status != "" {
		resume.Status = req.Status
	}
	if req.Summary != "" {
		resume.Summary = req.Summary
	}
	resume.UpdatedAt = time.Now()
	if err := s.repo.Update(resume); err != nil {
		return nil, apperrors.ErrInternalServer
	}
	resp := models.ToResumeResponse(resume)
	return &resp, nil
}

func (s *service) DeleteResume(id string, userID uint) error {
	if _, err := s.repo.FindByID(id, userID); err != nil {
		return apperrors.ErrNotFound
	}
	return s.repo.Delete(id, userID)
}

func (s *service) DuplicateResume(id string, userID uint) (*models.ResumeResponse, error) {
	original, err := s.repo.FindByID(id, userID)
	if err != nil {
		return nil, apperrors.ErrNotFound
	}
	dup := &models.Resume{
		ID:                   uuid.NewString(),
		UserID:               userID,
		Title:                fmt.Sprintf("%s (Copy)", original.Title),
		TemplateID:           original.TemplateID,
		Status:               "draft",
		Summary:              original.Summary,
		AtsScore:             original.AtsScore,
		CompletionPercentage: original.CompletionPercentage,
	}
	if err := s.repo.Create(dup); err != nil {
		return nil, apperrors.ErrInternalServer
	}
	resp := models.ToResumeResponse(dup)
	return &resp, nil
}
