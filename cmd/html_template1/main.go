package main

import (
	"fmt"
	"html/template"
	"io/fs"
	"net/http"
	"path/filepath"

	"github.com/gin-gonic/gin"
)

type User struct {
	Name  string
	Email string
}

type Item struct {
	Name  string
	Price float64
}

func LoadTemplatesRecursively(pattern string) *template.Template {
	t := template.New("")
	filepath.WalkDir(pattern, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		if ext := filepath.Ext(path); ext == ".html" {
			_, err = t.ParseFiles(path)
		}
		return err
	})
	return t
}

func main() {
	router := gin.Default()
	// // router.LoadHTMLGlob("templates/{*,includes/*}.html")
	// k1, err := filepath.Glob("templates/{*}.html")
	// if err != nil {
	// 	panic(err)
	// }
	// fmt.Println("----------------")
	// fmt.Println(k1)
	// fmt.Println("----------------")
	// for _, it := range k1 {
	// 	fmt.Println(it)
	// }
	// fmt.Println("----------------")

	// fmt.Println("----------------")
	// 加载模板文件
	// 使用 Glob 模式加载所有模板文件
	// router.LoadHTMLGlob("templates/*.*")
	// router.LoadHTMLGlob("templates/**/*.*")
	// 如果需要加载子目录，可以使用：
	// router.LoadHTMLGlob("templates/**/*")

	// 或者使用 LoadHTMLFiles 明确指定文件
	// router.LoadHTMLFiles(
	// 	"templates/base.html",
	// 	"templates/includes/header.html",
	// 	"templates/includes/footer.html",
	// 	"templates/includes/sidebar.html",
	// 	"templates/home.html",
	// 	"templates/about.html",
	// )

	d1 := LoadTemplatesRecursively("templates")

	fmt.Println("----------------")

	for _, tmpl := range d1.Templates() {
		fmt.Println(tmpl.Name())
	}
	fmt.Println("----------------")
	router.SetHTMLTemplate(d1)
	// 首页路由
	router.GET("/", func(c *gin.Context) {
		c.HTML(http.StatusOK, "base.html", gin.H{
			"PageTitle": "欢迎页面",
			"User":      User{Name: "张三", Email: "zhangsan@example.com"},
			"Items": []Item{
				{Name: "商品A", Price: 99.99},
				{Name: "商品B", Price: 149.99},
				{Name: "商品C", Price: 199.99},
			},
			"News":    "这是最新的消息内容！",
			"ShowAds": true,
		})
	})

	// 关于页面路由
	router.GET("/about", func(c *gin.Context) {
		c.HTML(http.StatusOK, "base.html", gin.H{
			"PageTitle": "关于我们",
			"User":      User{Name: "李四", Email: "lisi@example.com"},
			"TeamMembers": []string{
				"张三 - 前端开发",
				"李四 - 后端开发",
				"王五 - UI设计",
			},
			"ShowAds": false,
		})
	})

	// 启动服务器
	router.Run(":8080")
}
