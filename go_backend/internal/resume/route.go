package resume

import (
	"resume_builder/common/middleware"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(rg *gin.RouterGroup, h *Handler) {
	r := rg.Group("/resumes", middleware.AuthMiddleware())
	{
		r.GET("", h.GetResumes)
		r.POST("", h.CreateResume)
		r.GET("/:id", h.GetResumeByID)
		r.PUT("/:id", h.UpdateResume)
		r.DELETE("/:id", h.DeleteResume)
		r.POST("/:id/duplicate", h.DuplicateResume)
	}
}
