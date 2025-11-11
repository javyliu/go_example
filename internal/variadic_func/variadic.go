package variadic_func

import "fmt"

func VariadicFunc(args ...int) int {
	if len(args) == 0 {
		return 0
	}

	sum := 0
	for idx, arg := range args {
		fmt.Println("idx is: ", idx, "arg is:", arg)
		sum += arg
	}
	return sum
}

func TVariables() {
	fmt.Println("------------------------------------------------------")
	fmt.Println("VariadicFunc(1, 2, 3):", VariadicFunc(1, 2, 3))
	fmt.Println("VariadicFunc(4, 5):", VariadicFunc(4, 5))
	fmt.Println("VariadicFunc():", VariadicFunc())
}
