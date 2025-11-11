package subcommands

// 我们使用 NewFlagSet 函数声明一个子命令，然后继续定义此子命令特有的新标志。

import (
	"flag"
	"fmt"
	"os"
)

func TSubcommands() {
	fmt.Println("------------------------------")

	fooCmd := flag.NewFlagSet("foo", flag.ExitOnError)

	fooEnabled := fooCmd.Bool("enable", false, "enable foo")
	fooName := fooCmd.String("name", "foo", "name of foo")

	barCmd := flag.NewFlagSet("bar", flag.ExitOnError)
	barLevel := barCmd.Int("level", 1, "level of bar")

	if len(os.Args) < 2 {
		fmt.Println("expected 'foo' or 'bar' subcommands")
		os.Exit(1)
	}

	switch os.Args[1] {
	case "foo":
		fooCmd.Parse(os.Args[2:])
		fmt.Println("foo enabled:", *fooEnabled)
		fmt.Println("foo name:", *fooName)
		fmt.Println("tail:", fooCmd.Args())
	case "bar":
		barCmd.Parse(os.Args[2:])
		fmt.Println("bar level:", *barLevel)
		fmt.Println("tail:", barCmd.Args())
	default:
		fmt.Println("expected 'foo' or 'bar' subcommands")
		os.Exit(1)
	}
}
