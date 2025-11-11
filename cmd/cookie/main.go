package main

import "github.com/gin-gonic/gin"

func CookieTool() gin.HandlerFunc {
	// 1. 设置cookie
	// 2. 获取cookie
	// 3. 删除cookie

	return func(c *gin.Context) {
		// 1. 设置cookie
		// 2. 获取cookie
		name, err := c.Cookie("name")
		if err != nil || name != "javy" {
			c.JSON(200, gin.H{"error": "Forbidden with no cookie"})
			c.Abort()

		}

		c.Next()

	}
}

func setupRouter() *gin.Engine {
	r := gin.New()

	r.GET("/login", func(c *gin.Context) {
		// 时间为秒
		c.SetCookie("name", "javy", 60, "/", "localhost", false, true)
		c.JSON(200, gin.H{"data": "Login success"})
	})

	r.GET("/home", CookieTool(), func(ctx *gin.Context) {
		ctx.JSON(200, gin.H{"data": "Your home page"})
	})
	return r
}

func main() {
	r := setupRouter()
	r.Run(":8080")
}
