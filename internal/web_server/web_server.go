package web_server

import (
	"fmt"
	"net/http"
	"time"
)

// 使用req.Context 上下文来得到错误，但不知具体是如何实现的
// Context携带截止时间、取消信号以及其他请求作用域的值跨越 API 边界和 Go 协程。
// 每个请求都会由context.Context机制创建一个context.Context，并可通过Context()方法获取。
func hello(w http.ResponseWriter, req *http.Request) {
	ctx := req.Context()
	fmt.Println("server: hello handler started")
	defer fmt.Println("server: hello handler ended")

	select {
	case <-time.After(10 * time.Second):
		fmt.Fprintf(w, "hello\n")
	case <-ctx.Done():
		fmt.Println("server donw: in ctx.done")
		err := ctx.Err()
		fmt.Println("server err:", err)
		internalError := http.StatusInternalServerError
		fmt.Println("server err1", internalError)
		http.Error(w, err.Error(), internalError)
	}
}

// 使用http 监听8090 端口， 使用hello 处理程序来处理，req.context 上下文来处理错误状态
func WebListen() {
	http.HandleFunc("/hello", hello)
	http.ListenAndServe(":8090", nil)
}
