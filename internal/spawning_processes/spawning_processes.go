package spawningprocesses

import (
	"fmt"
	"io"
	"os/exec"
)

func TSpawningProcesses() {
	dateCmd := exec.Command("date")
	dateOut, err := dateCmd.Output()
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println("> date ", string(dateOut)) // dateCmd.Run()

	dateOut, err = exec.Command("date", "-I").Output()

	if err != nil {
		fmt.Println("-------error:", err)
		switch e := err.(type) {
		case *exec.Error:
			fmt.Println("1 failed executing:", err)
		case *exec.ExitError:
			fmt.Println("2 exit status:", e.ExitCode(), "stderr:", string(e.Stderr))
		default:
			fmt.Println("3 unknown error:", err)
			panic(err)
		}
		return
	}

	fmt.Println("> date -I ", string(dateOut))

	fmt.Println("-------------grep hello-------------")
	grepCmd := exec.Command("grep", "hello")
	grepIn, _ := grepCmd.StdinPipe()
	grepOut, _ := grepCmd.StdoutPipe()
	grepCmd.Start()
	grepIn.Write([]byte("hello grep\ngoodbye grep\ni have a hello word\n"))
	grepIn.Close()
	grepBytes, _ := io.ReadAll(grepOut)
	grepCmd.Wait()
	fmt.Println("> grep hello: ", string(grepBytes))
	fmt.Println("-------------ls -a -l -h -------------")

	/*
		请注意，在生成命令时，我们需要提供明确划分的命令和参数数组，
		而不是只能传入一个命令行字符串。如果你想用字符串生成完整的命令，可以使用 bash 的 -c 选项：
	*/
	lsCmd := exec.Command("ls", "-a", "-l", "-h")
	lsOut, err := lsCmd.Output()
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println("> ls -a -l -h : ", string(lsOut))
}
