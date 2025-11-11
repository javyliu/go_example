package environments

import (
	"fmt"
	"os"
	"runtime"
	"strings"
)

func TEnvironments() {
	fmt.Println("--------------------Environments--------------------")

	fmt.Println("GOOS:", runtime.GOOS)
	fmt.Println("GOARCH:", runtime.GOARCH)
	fmt.Println("USER:", os.Getenv("USER"))
	fmt.Println("RUBY VERSION:", os.Getenv("RUBY_VERSION"))

	fmt.Println("--------------------Environments--list------------------")

	for _, e := range os.Environ() {

		pair := strings.SplitN(e, "=", 2)
		fmt.Println(pair[0])
	}
}
