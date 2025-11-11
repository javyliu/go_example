package routes

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func pingRoutes(gr *gin.RouterGroup) {
	ping := gr.Group("/ping")
	ping.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "pong"})
	})
}
