package main

import (
	"html/template"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

func formatAsDate(t time.Time) string {
	return t.Format("2006/01/02")
}

func setupRouter() *gin.Engine {
	route := gin.Default()
	route.SetFuncMap(template.FuncMap{
		"formatAsDate": formatAsDate,
	})

	route.LoadHTMLFiles("./testdata/raw.tmpl")

	route.GET("/raw", func(c *gin.Context) {
		c.HTML(http.StatusOK, "raw.tmpl", gin.H{
			"now": time.Now(),
		})
	})
	return route
}

func main() {
	route := setupRouter()
	route.Run(":8080")
}
