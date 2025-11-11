package commandargs

import (
	"fmt"
	"os"
)

func TCommandArgs() {
	fmt.Println("--------------------------")
	argsWithProg := os.Args
	argsWithoutProg := os.Args[1:]

	arg := os.Args[3]

	fmt.Println("argsWithProg", argsWithProg)
	fmt.Println("argsWithoutProg", argsWithoutProg)
	fmt.Println("arg[3]", arg)
}
