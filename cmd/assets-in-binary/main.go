package main

import (
	"embed"
	"html/template"
	"net/http"

	"github.com/gin-gonic/gin"
)

//go:embed assets/* templates/*
var fs embed.FS

func main() {
	router := gin.Default()
	temp := template.Must(template.New("").ParseFS(fs, "templates/*.tmpl", "templates/**/*.tmpl"))
	router.SetHTMLTemplate(temp)
	router.StaticFS("/public", http.FS(fs))

	router.GET("/", func(c *gin.Context) {
		c.HTML(http.StatusOK, "index.tmpl", gin.H{
			"title": "Main website",
		})
	})

	router.GET("/foo", func(c *gin.Context) {
		c.HTML(http.StatusOK, "bar.tmpl", gin.H{
			"title": "Foo website",
		})
	})

	router.GET("favicon.ico", func(c *gin.Context) {
		file, _ := fs.ReadFile("assets/favicon.ico")
		c.Data(http.StatusOK, "image/x-icon", file)
		// c.FileFromFS("favicon.ico", http.FS(fs))
	})

	router.Run(":8080")
}
