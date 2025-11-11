package main

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type testHeader struct {
	Rate   string `header:"Rate" binding:"required"`
	Domain string `header:"Domain" binding:"required"`
}

func main() {
	r := gin.Default()
	r.GET("/", func(c *gin.Context) {
		var h testHeader
		if err := c.ShouldBindHeader(&h); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"Rate": h.Rate, "Domain": h.Domain})
	})

	r.GET("/local/file", func(c *gin.Context) {
		c.File("./main.go")
	})

	var fs http.FileSystem = http.Dir("./")
	r.GET("/fs/file", func(c *gin.Context) {
		c.FileFromFS("./main.go", fs)
	})

	r.Use(Logger())
	r.GET("/test", func(c *gin.Context) {
		example := c.MustGet("example").(string)
		c.String(http.StatusOK, "Hello %s", example)
	})

	r.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "pong",
		})
	})

	authorized := r.Group("/admin", gin.BasicAuth(gin.Accounts{
		"foo":    "bar",
		"austin": "1234",
		"lena":   "hello2",
		"manu":   "1234",
	}))

	authorized.GET("/secrets", func(c *gin.Context) {
		user := c.MustGet(gin.AuthUserKey).(string)
		if secret, ok := secrets[user]; ok {
			c.JSON(http.StatusOK, gin.H{"user": user, "secret": secret})
		} else {
			c.JSON(http.StatusOK, gin.H{"user": user, "secret": "NO SECRET :("})
		}
	})

	r.GET("/cookie", func(c *gin.Context) {
		cookie, err := c.Cookie("gin_cookie")

		if err != nil {
			// cookie = "NotSet"
			// Using http.Cookie struct for more control
			c.SetCookieData(&http.Cookie{
				Name:     "gin_cookie",
				Value:    "test",
				Path:     "/",
				Domain:   "localhost",
				MaxAge:   3600,
				Secure:   false,
				HttpOnly: true,
				// Additional fields available in http.Cookie
				Expires: time.Now().Add(24 * time.Hour),
				// Partitioned: true, // Available in newer Go versions
			})
		}

		fmt.Printf("Cookie value: %s \n", cookie)
	})

	r.Run()
}

var secrets = gin.H{
	"foo":    gin.H{"email": "2Bq0S@example.com", "phone": "123433"},
	"austin": gin.H{"email": "2Bq0S@example.com", "phone": "666"},
	"lena":   gin.H{"email": "2Bq0S@example.com", "phone": "523443"},
}

// custom middleware
func Logger() gin.HandlerFunc {
	return func(c *gin.Context) {
		t := time.Now()
		c.Set("example", "123")

		c.Next()
		latency := time.Since(t)
		log.Print(latency)
		status := c.Writer.Status()
		log.Printf("path: %s - latency: %v - status: %d", c.Request.URL.Path, latency, status)
	}
}
