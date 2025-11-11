package main

import (
	"net/http"

	"github.com/CloudyKit/jet/v6"
	"github.com/gin-gonic/gin"
)

var views = jet.NewSet(
	jet.NewOSFileSystemLoader("./views"),
	jet.InDevelopmentMode(), // 自动热重载模板，生产环境可去掉
)

func main() {
	r := gin.Default()
	// 2. 将Jet引擎设置为Gin的HTML渲染器
	// r.HTMLRender = jet.NewRenderer(views, ".jet")

	r.GET("/", func(c *gin.Context) {
		// c.HTML(http.StatusOK, "index.jet", gin.H{
		// 	"title": "Home",
		// 	"user":  "Javy",
		// })
		t, err := views.GetTemplate("index.jet")
		if err != nil {
			c.String(http.StatusInternalServerError, err.Error())
			return
		}
		err = t.Execute(c.Writer, nil, gin.H{
			"title": "Home",
			"user":  "Javy",
		})
		if err != nil {
			c.String(http.StatusInternalServerError, err.Error())
		}
	})

	r.GET("/about", func(c *gin.Context) {
		// c.HTML(http.StatusOK, "about.jet", gin.H{
		// 	"title": "About",
		// })
		t, err := views.GetTemplate("about.jet")

		// gin.HTMLRender(c, http.StatusOK, t)
		// c.HTML(http.StatusOK, t)
		if err != nil {
			c.String(http.StatusInternalServerError, err.Error())
			return
		}
		err = t.Execute(c.Writer, nil, gin.H{
			"title": "About",
		})
		if err != nil {
			c.String(http.StatusInternalServerError, err.Error())
		}
	})

	r.Run(":8080")
}
