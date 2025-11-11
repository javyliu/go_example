package recursion

import "fmt"

func fact(n int) int {
	if n == 0 {
		return 1
	}
	return n * fact(n-1)
}

func TFact() {
	fmt.Println("--------------------------")

	fmt.Println(fact(7))
	var fib func(n int) int

	
	//	匿名函数也可以是递归的，但这需要在定义函数之前使用var显式声明一个变量来存储该函数。
	
	fib = func(n int) int {
		if n < 2 {
			return n
		}
		return fib(n-1) + fib(n-2)

	}

	fmt.Println(fib(7))
	fmt.Println(fib(0))
	fmt.Println(fib(1))
	fmt.Println(fib(2))
}
