package main

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

var db = make(map[string]string)

/*
	使用以下命令给db赋值
	curl -X "POST" http://localhost:8080/admin -H "authorization: Basic $(echo -n foo:bar | base64)" -H 'content-type: application/json' -d '{"value":"bar"}'
	curl -X "POST" http://localhost:8080/admin -H "authorization: Basic $(echo -n manu:123 | base64)" -H 'content-type: application/json' -d '{"value":"123"}'
	然后调用以下命令返回正确的值
	curl -X "GET" http://localhost:8080/user/foo
	curl -X "GET" http://localhost:8080/user/manu
	db中不存在的用户会返回'no value'状态
	curl -X "GET" http://localhost:8080/user/javy
*/

func setupRouter() *gin.Engine {
	r := gin.Default()

	r.GET("/ping", func(c *gin.Context) {
		c.String(http.StatusOK, "pong")
	})

	r.GET("/user/:name", func(ctx *gin.Context) {
		user := ctx.Param("name")

		value, ok := db[user]
		fmt.Println("------------------")
		fmt.Println(value, ok)
		fmt.Println("------------------")
		if ok {
			ctx.JSON(http.StatusOK, gin.H{"user": user, "value": value})
		} else {
			ctx.JSON(http.StatusOK, gin.H{"user": user, "status": "no value"})

		}
	})

	authorize := r.Group("/", gin.BasicAuth(gin.Accounts{
		"foo":  "bar",
		"manu": "123",
	}))

	authorize.POST("admin", func(ctx *gin.Context) {
		user := ctx.MustGet(gin.AuthUserKey).(string)
		fmt.Println("--------------")
		fmt.Println(user)
		fmt.Println("--------------")
		var json struct {
			Value string `json:"value" binding:"required"`
		}

		if ctx.Bind(&json) == nil {
			db[user] = json.Value
			ctx.JSON(http.StatusOK, gin.H{"status": "ok"})
		}
	})

	return r
}
func main() {
	r := setupRouter()
	r.Run(":8080")
}
