package main

import (
	"errors"
	"fmt"
	"io"
	"log"
	"math/rand"
	"net"
	"net/http"
	"os"
	"sync"
	"time"
)

func Topenfile() {
	f, err := os.Open("./test.txt")

	if err, ok := err.(*os.PathError); ok {
		fmt.Println("File at path", err.Path, "failed to open")
		return
	}

	fmt.Println(f.Name(), "opened successfully")
}

func Tlookuphost() {
	addr, err := net.LookupHost("google1.com")
	if err, ok := err.(*net.DNSError); ok {
		if err.Timeout() {
			fmt.Println("operation timed out")
		} else if err.Temporary() {
			fmt.Println("temporary error")
		} else {
			fmt.Println("generic error:", err)
		}
		return
	}
	fmt.Println(addr)
}

func TrecoverError() {
	go func() {
		defer func() {
			if e := recover(); e != nil {
				log.Printf("revover: %v\n", e)
			}
		}()
		panic("煎鱼糊了")
	}()

	log.Println("Go 编程之旅：一起用GO做项目")
}
func TcantrecoverErr() {
	m := make(map[int]string)
	for i := 0; i < 10; i++ {
		go func() {
			defer func() {
				if e := recover(); e != nil {
					log.Printf("recover 也捕获不到的错误:%v, %T", e)
				}
			}()
			m[i] = "并行给map赋值"
		}()
	}
	time.Sleep(5 * time.Second)
}

// 让go panic 的十种方法
// 数组/切片越界访问
func Tidxoutofrange() {
	names := []string{
		"煎鱼",
		"hello",
		"golang tour",
	}
	defer func() {
		if e := recover(); e != nil {
			log.Printf("recover: %v, %T\n", e, e)
		}
	}()
	name := names[len(names)]
	fmt.Printf("name: %s\n", name)
}

type User struct {
	Name string
}

func (u *User) GetName() string {
	return u.Name
}

// 空指针调用
func Tnilreference() {
	defer func() {
		if e := recover(); e != nil {
			log.Printf("recover: %v, %T\n", e, e)
		}
	}()
	s := &User{Name: "煎鱼"}
	s = nil
	s.GetName()
}

// 过早地关闭HTTP响应体导致panic
// 过早关闭 HTTP 响应体
func TEarlyCloseConnection() {
	resp, err := http.Get("https://xxx")
	// resp.Body 的调用应放在错误检查之前， 因为报错时resp返回的是nil, 所以应把此行放到err判断之后
	if err != nil {
		log.Fatal("http.Get err: %v, %T", err, err)
	}
	defer resp.Body.Close()
	fmt.Println(resp.Body)
}

// 最佳实践
// 总是检查错误
// 总是使用 defer 关闭响应体
// 完全读取响应体（即使不需要内容）以确保连接可以被重用
// 考虑使用 http.Client 而不是直接使用 http.Get，以便更好地控制超时等设置
// 以下为更健壮的实现
func TfetchURL(url string) ([]byte, error) {
	resp, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("HTTP request failed: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code : %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}
	return body, nil
}

// divide zero
// 除以零

func Tdivide(a, b int) int {
	//defer func() {
	//	if err := recover(); err != nil {
	//		log.Fatalf("recover error: %w", err)
	//	}
	//}()

	return a / b
}

// 向已关闭的通道发送消息

func TsendmsgToClosedChan() {
	defer func() {
		if err := recover(); err != nil {
			log.Fatalf("recover error: %w", err)
		}
	}()
	ch := make(chan string, 1)
	ch <- "煎鱼"
	close(ch)
	ch <- "Go 编程之旅"
}

// 重复关闭通道
func TcloseChanRepeatly() {
	defer func() {
		if err := recover(); err != nil {
			log.Fatalf("recover error: %v", err)
		}
	}()
	ch := make(chan string, 1)
	ch <- "Go 编程之旅"
	close(ch)
	close(ch)
}

// 关闭未初始化通道
func TcloseUninilizedChan() {
	defer func() {
		if err := recover(); err != nil {
			log.Fatalf("recover error: %v", err)
		}
	}()
	var ch chan string
	close(ch)
}

// 未初始化 map
func TuninitializedMap() {
	defer func() {
		if err := recover(); err != nil {
			//log.Fatalf("recover error: %v", err)
			log.Printf("recover error: %v\n", err)
		}
	}()
	var m map[string]string
	fmt.Println("在错误发生的行前还可以执行", "defer 中的recover 相当于try catch 中的finally")
	m["test"] = "test"

	fmt.Println("这里还会执行么", "不会执行")
}

// 跨协程“恐慌”处理

func ThandleErrBetweenGoroutine() {
	go func() {
		defer func() {
			if err := recover(); err != nil {
				log.Fatalf("recover.err: %v", err)
			}
		}()
		handle()
		//Tdivide(1, 0)
	}()
	time.Sleep(time.Second)
}

func handle() {
	go Tdivide(1, 0)
}

// sync 计数为负数
func TnegativeCounter() {
	wg := sync.WaitGroup{}
	wg.Add(-1)
	wg.Wait()
}

// ------异常处理---------
func ThandleError() {
	err := funcA()
	if err == nil {
		fmt.Printf("err is nil\n")
	} else {
		fmt.Printf("err is %v\n", err)
	}
}

// 返回的是 “err is nil ", 期望的是 “err is foo ”原因是 panic 异常处理机制不会自动将错误信息传递给 error，所以要在 funcA 函数中进行显式的传递

func funcA() (err error) {
	defer func() {
		if p := recover(); p != nil {
			fmt.Printf("panic recover! p: %v \n", p)

			str, ok := p.(string)
			if ok {
				err = errors.New(str)
			} else {
				err = errors.New("panic")
			}
			//debug.PrintStack()
		}
	}()
	return funcB()
}

func funcB() error {
	rand.Seed(time.Now().UnixNano())
	panic("foo")
	fmt.Println("panic 后面的代码不会执行")
	return errors.New("Success")
}

// 通道使用1

func TchanUsage() {
	ch1 := make(chan bool)
	fmt.Println("ch1:", ch1)

	go func() {
		for i := 0; i < 10; i++ {
			fmt.Println("子 Goroutine 中，i: ", i)
		}

		ch1 <- true
		fmt.Println("子 Goroutine 结束...")
	}()

	fmt.Println("主 Goroutine 被阻塞。。。")
	data := <-ch1
	fmt.Println("主Gorouting 拿到数据了， data: ", data)
}

// 带缓冲区通道 2

func TchanUsageWithCache() {
	ch1 := make(chan int, 5)
	fmt.Println("ch1:", ch1)
	go func() {
		//time.Sleep(1 * time.Second)
		for i := 0; i < 10; i++ {
			data := <-ch1
			fmt.Println("子Goroutine 拿数据， i：", data)

		}
		fmt.Println("子 Goroutine 结束...")
	}()

	for i := 0; i < 10; i++ {
		fmt.Println("主 Goroutine 写数据， i:", i)
		ch1 <- i
	}

	fmt.Println("主 Goroutine 结束...")
	time.Sleep(2 * time.Second)
}

// time.NewTimer 用法

// 基本用法, 延迟执行
func TtimerBase() {
	fmt.Println("Start:", time.Now())
	timer := time.NewTimer(2 * time.Second)
	<-timer.C
	fmt.Println("2 seconds later:", time.Now())
}

// 配合 select 实现超时控制
// 当临界点时，两个chan都可用，所以会返回不同的结果
func TtimerSelect() {
	done := make(chan bool)
	go func() {
		time.Sleep(2 * time.Second)
		done <- true
	}()

	select {
	case <-done:
		fmt.Println("task completed!")
	case <-time.NewTimer(2 * time.Second).C:
		fmt.Println("----------task is overtime!--------")
	}
}

//调试死锁问题
//如果遇到死锁错误，可以：
//检查所有 goroutine 的状态
//确保通道的发送和接收操作匹配
//使用 go run 或 go build 时添加 -race 标志检测数据竞争
//记住，预防死锁比尝试捕获死锁错误更重要，因为一旦发生这个错误，程序已经处于不可恢复的状态。

// time.Sleep 与 time.NewTimer 的区别, 一个是可以取消，一个不能
type Tcache[K comparable, V any] struct {
	data map[K]V
}

// 函数返回泛型类型时：需要指定类型
// c1 := NewCache[int, int]()
func NewCache[K comparable, V any]() *Tcache[K, V] {
	return &Tcache[K, V]{
		data: make(map[K]V),
	}
}

func (c *Tcache[K, V]) Set(key K, value V) {
	c.data[key] = value
}

func (c *Tcache[K, V]) Get(key K) (V, bool) {
	v, ok := c.data[key]
	return v, ok
}

func main() {
	c1 := NewCache[int, int]()
	c1.Set(10, 344)
	v, ok := c1.Get(10)
	fmt.Printf("value is %v, type is %T, is ok %v\n", v, v, ok)

	//===================
	//TtimerSelect()
	//TtimerBase()
	//---------------
	//Topenfile()
	//Tlookuphost()
	//TrecoverError()
	//Tidxoutofrange()
	//Tnilreference()
	//TcantrecoverErr()
	//TEarlyCloseConnection()
	//---------
	//txt, err := TfetchURL("https://m.pipgame.com")
	//if err != nil {
	//	log.Fatalf("fetch url error: %w", err)
	//}
	//log.Println(txt)
	//---------
	//Tdivide(1, 0)
	//TsendmsgToClosedChan()
	//TcloseChanRepeatly()
	//TcloseUninilizedChan()
	//TuninitializedMap()
	//ThandleErrBetweenGoroutine()
	//TnegativeCounter()
	//ThandleError()
	//TchanUsage()
	//TchanUsageWithCache()
}
