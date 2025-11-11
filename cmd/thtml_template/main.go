package main

// html/template 模板加载器，不好用，需要自己实现，同名会覆盖
import (
	"fmt"
	"html/template"
	"io/fs"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"
)

// LoadTemplates 递归加载模板目录，返回 *template.Template
func LoadTemplates(root string, funcMap template.FuncMap, debug bool) *template.Template {
	t := template.New("").Funcs(funcMap)

	filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		if strings.HasSuffix(path, ".html") {
			_, err = t.ParseFiles(path)
			if err != nil {
				fmt.Printf("❌ 解析模板 %s 失败: %v\n", path, err)
			} else if debug {
				fmt.Printf("✅ 已加载模板: %s\n", path)
			}
		}
		return nil
	})

	if debug {
		fmt.Println("\n📜 模板结构:")
		for _, tmpl := range t.Templates() {
			fmt.Printf(" - %s\n", tmpl.Name())
		}
	}

	return t
}

func main() {
	r := gin.Default()

	funcMap := template.FuncMap{
		"upper": func(s string) string { return strings.ToUpper(s) },
	}

	// ✅ 使用自定义模板加载器
	tmpl := LoadTemplates("templates", funcMap, true)
	r.SetHTMLTemplate(tmpl)

	r.GET("/", func(c *gin.Context) {
		c.HTML(http.StatusOK, "index.html", gin.H{
			"title": "Home",
			"user":  "Javy",
		})
	})

	r.GET("/about", func(c *gin.Context) {
		c.HTML(http.StatusOK, "about.html", gin.H{
			"title": "About",
			"user":  "Guest",
		})
	})

	r.Run(":8080")
}
