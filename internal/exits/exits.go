package exits

import (
	"fmt"
	"os"
)

func TExits() {
	defer fmt.Println("使用Exit退出将不会执行")

	os.Exit(1)
}
