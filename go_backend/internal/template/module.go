package template

import "github.com/gin-gonic/gin"

func Bootstrap(rg *gin.RouterGroup) {
	handler := NewHandler()
	RegisterRoutes(rg, handler)
}
