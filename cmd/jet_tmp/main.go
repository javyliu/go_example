package main

import (
	"net/http"
	"path/filepath"
	"strings"

	"github.com/CloudyKit/jet/v6"
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/render"
)

// JetRenderer 自定义Jet渲染器
type JetRenderer struct {
	TemplateSet *jet.Set
	Development bool
}

// NewJetRenderer 创建Jet渲染器实例
func NewJetRenderer(templatePath string, development bool) *JetRenderer {
	loader := jet.NewOSFileSystemLoader(templatePath)
	templateSet := jet.NewSet(
		loader,
		jet.DevelopmentMode(development),
	) // 开发模式：每次都会重新加载模板

	return &JetRenderer{
		TemplateSet: templateSet,
		Development: development,
	}
}

// JetRender 实现 gin.Render 接口
type JetRender struct {
	Template *jet.Set
	Name     string
	Data     any
}

// Instance return gin.Render 接口
func (j JetRenderer) Instance(name string, data any) render.Render {
	return JetRender{
		Template: j.TemplateSet,
		Name:     name,
		Data:     data,
	}
}

// Render 实现Gin的HTML渲染接口
func (r JetRender) Render(w http.ResponseWriter) error {
	t, err := r.Template.GetTemplate(r.Name)
	if err != nil {
		return err
	}

	// 将Gin的H（map[string]any）转换为Jet的VarMap
	var mapData jet.VarMap
	data := r.Data
	if data == nil {
		mapData = make(jet.VarMap)
	} else {
		switch data := data.(type) {
		case jet.VarMap:
			mapData = data
		case gin.H:
			mapData = make(jet.VarMap, len(data))
			for key, value := range data {
				mapData.Set(key, value)
			}
		default:
			mapData = make(jet.VarMap, 1)
			name := filepath.Base(r.Name)
			name = name[:(strings.LastIndex(name, "."))]
			mapData.Set(name, data)
		}
	}

	// 使用VarMap执行模板渲染
	return t.Execute(w, mapData, nil)

}

// WriteContentType 实现 gin.Render 接口
func (j JetRender) WriteContentType(w http.ResponseWriter) {
	header := w.Header()
	if val := header["Content-Type"]; len(val) == 0 {
		header["Content-Type"] = []string{"text/html; charset=utf-8"}
	}
}

type User struct {
	Name  string
	Age   int
	Addr  string
	Email string
}

func main() {
	r := gin.Default()
	r.Static("/assets", "./assets")
	// 初始化Jet渲染器，模板路径为"./templates"
	jetrender := NewJetRenderer("./templates", true)
	jetrender.TemplateSet.AddGlobal("version", "v1.0.0.0")
	// 设置Gin使用自定义的HTML渲染器
	r.HTMLRender = jetrender

	// 定义路由
	r.GET("/", func(c *gin.Context) {
		c.HTML(200, "index.jet", gin.H{
			"title":   "Home Page",
			"name":    "Javy",
			"version": "v1.0.0.0",
			"user":    User{Name: "Javy", Age: 18, Addr: "Beijing", Email: "javyliu@qq.com"},
			"params":  c.Query("user"),
			"vdata":   "-----------vdata",
		})
	})

	r.GET("/about", func(c *gin.Context) {
		c.HTML(200, "about.jet", gin.H{
			"title": "About Us",
		})
	})

	r.GET("/test", func(c *gin.Context) {
		c.HTML(200, "test.jet", User{Name: "Javy", Age: 18, Addr: "Beijing", Email: "javyliu@qq.com"})
	})

	r.GET("/users/:username", func(c *gin.Context) {
		c.HTML(200, "users/show.jet", gin.H{
			"title":   "Home Page",
			"name":    "Javy",
			"version": "v1.0.0.0",
			"user":    User{Name: "Javy", Age: 18, Addr: "Beijing", Email: "javyliu@qq.com"},
			"params":  c.Param("username"),
			"vdata":   "-----------vdata",
		})
	})

	// 启动服务
	r.Run(":8080")
}
