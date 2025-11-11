package recovers

import "fmt"

func mayPanic() {
	panic("会引发恐慌。main 的执行在恐慌点停止，并在延迟闭包中恢复")
}

func TRecover() {
	fmt.Println("---------------------------")

	defer func() {
		if err := recover(); err != nil {
			fmt.Println("recovered from Error:", err)
		}
	}()
	mayPanic()

	//以下这段代码将无法运行，因为 mayPanic 会引发恐慌。main 的执行在恐慌点停止，并在延迟闭包中恢复
	fmt.Println("after maypanic()")
}
