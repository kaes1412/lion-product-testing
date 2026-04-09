package server

import (
	"github.com/gin-gonic/gin"
)

func SetupRouter(handler *ProductHandler) *gin.Engine {
	r := gin.Default()

	api := r.Group("/api")
	{
		api.POST("/products", handler.Create)
		api.GET("/products", handler.GetAll)
	}

	return r
}
