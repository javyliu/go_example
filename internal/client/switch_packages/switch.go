package switchs

// 如果你想在路径中包含子目录（如 client/packagename），
// 这表示的是包的导入路径（import path），而不是包名本身。这种情况下：

// 目录结构：client/packagename/

// 文件中的包声明应该是：package packagename

// 导入时应使用完整路径：import "yourmodule/client/packagename"
// 导入包时需要直接使用路径
import (
	"fmt"
	"time"
)

func TSwitchs() {
	fmt.Println("--------------------Switch--------------------")

	i := 2
	fmt.Println("write a switch statement to check the value of i")

	switch i {
	case 1:
		fmt.Println("one")
	case 2:
		fmt.Println("two")
	case 3:
		fmt.Println("three")
	}

	switch time.Now().Weekday() {
	case time.Saturday, time.Sunday:
		fmt.Println("It's the weekend!")
	default:
		fmt.Println("It's a weekday.")
	}

	t := time.Now()
	switch {
	case t.Hour() < 12:
		fmt.Println("Good morning!")
	case t.Hour() < 17:
		fmt.Println("Good afternoon!")
	case t.Hour() < 20:
		fmt.Println("Good evening!")
	default:
		fmt.Println("Good night!")
	}

	whatAmI := func(i any) {
		switch i.(type) {
		case int:
			fmt.Println("I am an int")
		case string:
			fmt.Println("I am a string")
		case bool:
			fmt.Println("I am a bool")
		default:
			fmt.Println("I am of a different type")
		}

	}

	whatAmI(42)
	whatAmI("hello")
	whatAmI(true)
	whatAmI(3.14)
	whatAmI([]int{1, 2, 3})

}
