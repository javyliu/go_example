package routes

import "github.com/gin-gonic/gin"

var router = gin.Default()

func Run() {
	getRoutes()
	router.Run(":8080")
}

func getRoutes() {
	v1 := router.Group("/v1")
	{
		pingRoutes(v1)
		userRoutes(v1)
	}

	v2 := router.Group("/v2")
	{
		pingRoutes(v2)
		userRoutes(v2)
	}
}
