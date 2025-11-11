package channels

import (
	"fmt"
	"time"
)

func TChannels() {
	fmt.Println("-----------------------------")
	messages := make(chan string)

	go func() {
		messages <- "ping"
	}()

	msg := <-messages
	fmt.Println(msg)
}

func worker(done chan bool) {
	fmt.Println("working...")

	time.Sleep(time.Second)
	fmt.Println("done")
	done <- true
}

/*
我们可以使用通道在多个 goroutine 之间同步执行。这里有一个使用阻塞接收来等待一个 goroutine 完成的示例。
当等待多个 goroutine 完成时，
你可能更倾向于使用 WaitGroup。
*/
func TChannels2() {
	fmt.Println("-----------------------------")
	done := make(chan bool, 1)
	go worker(done)
	<-done
	fmt.Println("worker finished")

}

/*
当将通道用作函数参数时，你可以指定通道是仅用于发送还是接收值。这种明确性提高了程序的类型安全性。
*/

func ping(pings chan<- string, msg string) {
	pings <- msg
}

func pong(pings <-chan string, pongs chan<- string) {
	msg := <-pings
	pongs <- msg
}

func TChannels3() {
	fmt.Println("-----------------------------")
	pings := make(chan string, 1)
	pongs := make(chan string, 1)

	ping(pings, "这是传到 pings 的消息")
	pong(pings, pongs)

	fmt.Println("通过pongs接收到的消息:", <-pongs)
}

func TSelect() {
	c1 := make(chan string)
	c2 := make(chan string)

	go func() {
		time.Sleep(1 * time.Second)
		c1 <- "one"
	}()
	go func() {
		time.Sleep(2 * time.Second)
		c2 <- "two"
	}()

	for range 2 {
		select {
		case msg1 := <-c1:
			fmt.Println("接收到 c1 的消息:", msg1)
		case msg2 := <-c2:
			fmt.Println("接收到 c2 的消息:", msg2)
		}
	}
}

func TTimeout() {
	c1 := make(chan string, 1)
	go func() {
		time.Sleep(2 * time.Second)
		c1 <- "测试第一个通道"
	}()
	c1 <- "带缓存的通道可以不断发送消息"
	select {
	case res := <-c1:
		fmt.Println("接收到通道 c1 的消息:", res)
	case <-time.After(1 * time.Second):
		fmt.Println("通道 c1 超时")
	}

	fmt.Println("-------------缓冲为1的通道也会阻止----------------")

	c2 := make(chan string, 1)
	go func() {
		time.Sleep(2 * time.Second)
		c2 <- "测试第二个通道"
	}()

	select {
	case res := <-c2:
		fmt.Println("接收到通道 c2 的消息:", res)
	case <-time.After(3 * time.Second):
		fmt.Println("通道 c2 超时")
	}

}

func TNoBlockChannel() {
	messages := make(chan string)
	singals := make(chan bool)

	select {
	case msg := <-messages:
		fmt.Println("接收到消息:", msg)
	default:
		fmt.Println("没有接收到消息")
	}

	msg := "hi"
	select {
	case messages <- msg:
		fmt.Println("发送消息:", msg)
	default:
		fmt.Println("没有发送消息")

	}

	select {
	case msg := <-messages:
		fmt.Println("接收到消息:", msg)
	case sig := <-singals:
		fmt.Println("接收到信号:", sig)
	default:
		fmt.Println("没有接收到消息或信号")
	}
}

func TClosingChannel() {
	jobs := make(chan int, 5)
	done := make(chan bool)
	go func() {
		for {
			j, more := <-jobs
			if more {
				fmt.Println("接收到工作:", j)
			} else {
				fmt.Println("j is: ", j, "没有更多工作")
				done <- true
				return
			}
		}
	}()
	for i := range 3 {
		jobs <- i
		fmt.Println("发送工作:", i)
	}
	close(jobs)
	fmt.Println("发送完所有工作")
	// 等待工作完成
	<-done

	_, ok := <-jobs
	fmt.Println("jobs channel is closed:", !ok)
}

func TRangeOverChannels() {
	queue := make(chan string, 2)
	queue <- "one"
	queue <- "two"
	close(queue)
	for elem := range queue {
		fmt.Println("接收到队列元素:", elem)
	}
	fmt.Println("队列已关闭, 结论：我们可以使用 range 迭代通道中的元素，直到通道被关闭。也可以直接关闭一个非空的通道。")
}

func TChannelsShow() {
	TChannels()
	TChannels2()
	TChannels3()
	TSelect()
	fmt.Println("-----------------------------")
	TSelect()
	fmt.Println("-----------------------------")
	TTimeout()
	fmt.Println("-----------------------------")
	TNoBlockChannel()
	fmt.Println("-----------------------------")
	TClosingChannel()
	fmt.Println("-----------------------------")
	TRangeOverChannels()
}
