package main

// 这个是为了测试反向代理， 如果请求中有Forward这个头，那么就不走代理，直接请求目标服务， 如果没有这个头，走代理， 即 Reverse 返回的方法

import (
	"container/list"
	"fmt"
	"io"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()
	// r.Use(ForwardMid)
	r.Any("/*proxyPath", ForwardMid, Reverse("http://127.0.0.1:8080"))

	if err := r.Run(":8888"); err != nil {
		panic(err)
	}
}

type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

/* 层序遍历 */
func levelOrder(root *TreeNode) []any {
	// 初始化队列，加入根节点
	queue := list.New()
	queue.PushBack(root)
	// 初始化一个切片，用于保存遍历序列
	nums := make([]any, 0)
	for queue.Len() > 0 {
		// 队列出队
		node := queue.Remove(queue.Front()).(*TreeNode)
		// 保存节点值
		nums = append(nums, node.Val)
		if node.Left != nil {
			// 左子节点入队
			queue.PushBack(node.Left)
		}
		if node.Right != nil {
			// 右子节点入队
			queue.PushBack(node.Right)
		}
	}
	return nums
}

// 这个中间件是不走代理的请求
func ForwardMid(c *gin.Context) {
	if v := c.GetHeader("Forward"); strings.ToLower(v) == "ok" {
		fmt.Println(c.Request.URL.String(), "requesturl", c.Request.RequestURI, "schema", c.Request.URL.Scheme, "----------ForwardMid", c.Request)

		req := c.Request.Clone(c.Request.Context())
		target := "https://www.baidu.com"
		remote, _ := url.Parse(fmt.Sprintf("%s%s", target, c.Request.RequestURI))
		req.URL = remote
		req.Host = remote.Host
		fmt.Println("---------请求地址------", req.URL.String())
		resp, err := http.DefaultTransport.RoundTrip(req)
		if err != nil {
			http.Error(c.Writer, err.Error(), http.StatusServiceUnavailable)
			fmt.Println("---------报错------")
			c.Abort()
			return
		}

		defer resp.Body.Close()
		copyHeader(c.Writer.Header(), resp.Header)
		c.Writer.WriteHeader(resp.StatusCode)
		io.Copy(c.Writer, resp.Body)
		fmt.Println("---------请求成功------", resp.StatusCode, resp.Body)
		c.Abort()
		return

	}
	c.Next()
}

func copyHeader(dst http.Header, src http.Header) {
	for k, vv := range src {
		for _, v := range vv {
			dst.Add(k, v)
		}
	}
}

// 反向代理, 代理到指定的服务，相当于nginx的反向代理
func Reverse(agent string) gin.HandlerFunc {
	remote, _ := url.Parse(agent)
	proxy := httputil.NewSingleHostReverseProxy(remote)
	proxy.Director = func(req *http.Request) {
		// copyHeader(req.Header, c.Request.Header)
		req.Host = remote.Host
		req.URL.Host = remote.Host
		req.URL.Scheme = remote.Scheme
	}
	return func(c *gin.Context) {
		fmt.Println("-------in reverse")

		// done := c.Request.Context().Done()

		// // 如果客户端断开连接，可以在这里取消或记录
		// go func() {
		// 	<-done
		// 	fmt.Println("Client closed connection")
		// }()
		proxy.ServeHTTP(c.Writer, c.Request)

	}
}
