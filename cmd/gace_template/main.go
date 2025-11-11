package main

import (
	"github.com/gin-gonic/gin"
	"github.com/yosssi/ace"
)

// ace 模板已不再维护，所以取消选择
func setupRouter() *gin.Engine {
	r := gin.Default()
	r.GET("/ace-example", func(c *gin.Context) {
		tpl, err := ace.Load("./ace-example", "", nil)
		if err != nil {
			panic(err)
		}
		err = tpl.Execute(c.Writer, gin.H{
			"title": "Ace Example",
			"Title": "Ace Example-----------",
		})
		if err != nil {
			panic(err)
		}
	})
	return r
}

func main() {
	r := setupRouter()
	r.Run(":8080")
}
