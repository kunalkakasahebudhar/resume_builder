package template

import "github.com/gin-gonic/gin"

func RegisterRoutes(rg *gin.RouterGroup, h *Handler) {
	t := rg.Group("/templates")
	{
		t.GET("", h.GetTemplates)
		t.GET("/:id", h.GetTemplateByID)
	}
}
