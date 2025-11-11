package execingprocesses

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"os/exec"
	"syscall"
)

func TExecingProcesses() {
	fmt.Println("--------------------------")
	binary, lookErr := exec.LookPath("ls")
	fmt.Println("binary:", binary)
	if lookErr != nil {
		panic(lookErr)
	}
	cmd := exec.Command(binary, "-l", "-a")
	// cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	// cmd.Stderr = os.Stderr
	err := cmd.Run()
	if err != nil {
		panic(err)
	}
	fmt.Println("--------using syscall------------------")
	fmt.Println("核心特点：替换当前进程为新程序（无子进程）\n使用场景：需要完全替换当前进程（如实现 Unix 的 exec 行为）")

	args := []string{"ls", "-a", "-l", "-h"}
	env := os.Environ()
	// env := []string{"TERM=xterm", "USER=me"}
	execErr := syscall.Exec(binary, args, env)
	if execErr != nil {
		panic(execErr)
	}
	fmt.Println("syscall.Exec 会完全替换当前进程，因此无法返回，syscall.Exec 后的代码不会执行")
	fmt.Println("--------using syscall end------------------")

}

func getOutput(reader io.Reader) {
	r := bufio.NewReader(reader)
	for true {
		line, _, err := r.ReadLine()
		if err != nil {
			if err == io.EOF {
				break
			}
			fmt.Println(err)
			return
		}
		fmt.Println(string(line))
	}
}
