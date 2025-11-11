package goroutines

import (
	"fmt"
	"time"
)

func f(from string) {
	for i := range 3 {
		fmt.Println(from, ":", i)
	}
}

func TGoutine() {
	f("direct")

	go f("goutine")
	go f("goutine-1")
	go f("goutine-2")

	go func(msg string) {
		fmt.Println(msg)
	}("going")

	time.Sleep(time.Second * 2)
	fmt.Println("done")
}
