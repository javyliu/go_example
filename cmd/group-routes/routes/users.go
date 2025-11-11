package routes

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func userRoutes(gr *gin.RouterGroup) {
	users := gr.Group("/users")
	users.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"users": []string{"user 1", "user 2", "user 3"}})
	})

	users.GET("/comments", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"comments": "users comments"})
	})

	users.GET("/pictures", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{"pictures": "users pictures"})
	})
}
