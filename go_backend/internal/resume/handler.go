package resume

import (
	"net/http"
	apperrors "resume_builder/common/errors"
	"resume_builder/common/constants"
	"resume_builder/common/utils"
	"resume_builder/internal/resume/models"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	svc Service
}

func NewHandler(svc Service) *Handler {
	return &Handler{svc: svc}
}

func userID(c *gin.Context) uint {
	id, _ := c.Get("user_id")
	return id.(uint)
}

func (h *Handler) GetResumes(c *gin.Context) {
	resumes, err := h.svc.GetResumes(userID(c))
	if err != nil {
		apperrors.Handle(c, err)
		return
	}
	utils.SendSuccess(c, http.StatusOK, constants.MsgSuccess, resumes)
}

func (h *Handler) GetResumeByID(c *gin.Context) {
	resume, err := h.svc.GetResumeByID(c.Param("id"), userID(c))
	if err != nil {
		apperrors.Handle(c, err)
		return
	}
	utils.SendSuccess(c, http.StatusOK, constants.MsgSuccess, resume)
}

func (h *Handler) CreateResume(c *gin.Context) {
	var req models.CreateResumeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.SendError(c, http.StatusBadRequest, err.Error())
		return
	}
	resume, err := h.svc.CreateResume(userID(c), &req)
	if err != nil {
		apperrors.Handle(c, err)
		return
	}
	utils.SendSuccess(c, http.StatusCreated, constants.MsgCreated, resume)
}

func (h *Handler) UpdateResume(c *gin.Context) {
	var req models.UpdateResumeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.SendError(c, http.StatusBadRequest, err.Error())
		return
	}
	resume, err := h.svc.UpdateResume(c.Param("id"), userID(c), &req)
	if err != nil {
		apperrors.Handle(c, err)
		return
	}
	utils.SendSuccess(c, http.StatusOK, constants.MsgUpdated, resume)
}

func (h *Handler) DeleteResume(c *gin.Context) {
	if err := h.svc.DeleteResume(c.Param("id"), userID(c)); err != nil {
		apperrors.Handle(c, err)
		return
	}
	utils.SendSuccess(c, http.StatusOK, constants.MsgDeleted, nil)
}

func (h *Handler) DuplicateResume(c *gin.Context) {
	resume, err := h.svc.DuplicateResume(c.Param("id"), userID(c))
	if err != nil {
		apperrors.Handle(c, err)
		return
	}
	utils.SendSuccess(c, http.StatusCreated, constants.MsgCreated, resume)
}
