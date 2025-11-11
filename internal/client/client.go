package client

import (
	"bufio"
	"bytes"
	"fmt"
	"net/http"
	"os"
)

// bufio.NewScanner 是 Go 语言中用于高效读取文本数据的常用工具，特别适合逐行读取输入
func TestGet() {
	resp, err := http.Get("https://www.pipgame.com")
	if err != nil {
		panic(err)
	}

	defer resp.Body.Close()

	fmt.Println("Response status:", resp.Status)

	scanner := bufio.NewScanner(resp.Body)
	for i := 0; scanner.Scan() && i < 5; i++ {
		fmt.Println(scanner.Text())

	}

	if err := scanner.Err(); err != nil {
		panic(err)
	}

}

// 从标准输入创建Scanner
func TScanFromStdin() {
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Println("Please enter some text (type 'exit' to quit):")
	// 使用 scanner.Scan() 方法逐行读取输入
	for scanner.Scan() {
		text := scanner.Text()
		if text == "exit" {
			break
		}
		fmt.Println("You entered:", text)
	}

	// 检查扫描过程中是否有错误
	if err := scanner.Err(); err != nil {
		fmt.Println("Error reading input:", err)
	}
}

// 从文件读取
func TScanFromFile(filename string) {
	file, err := os.Open(filename)
	if err != nil {
		fmt.Println("Error opening file:", err)
		return
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	// scanner.Split(bufio.ScanWords) // 默认是ScanLines

	fmt.Println("Reading from file:", filename)
	for scanner.Scan() {
		fmt.Println(scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		fmt.Println("Error reading file:", err)
	}
}

// 自定义缓冲区大小
func TScanWithCache() {
	scanner := bufio.NewScanner(os.Stdin)
	buf := make([]byte, 64*1024)   // 64KB 缓冲区
	scanner.Buffer(buf, 1024*1024) // 设置缓冲区大小,最大1MB

	for scanner.Scan() {
		text := scanner.Text()
		if text == "exit" {
			break
		}
		fmt.Println("You entered:", text)
	}
	if err := scanner.Err(); err != nil {
		fmt.Println("Error reading line:", err)
	}

}

// 处理大行
func TScanWithLargeLine() {
	scanner := bufio.NewScanner(os.Stdin)
	maxLineSize := 1024 * 1024 // 1MB
	buf := make([]byte, maxLineSize)
	scanner.Buffer(buf, maxLineSize)

	for scanner.Scan() {
		text := scanner.Text()
		if text == "exit" {
			break
		}
		fmt.Println("You entered:", text, len(text))
	}

	if err := scanner.Err(); err != nil {
		fmt.Println("Error reading line:", err)
	}
}

func atComma(data []byte, atEOF bool) (advance int, token []byte, err error) {
	start := 0
	for ; start < len(data); start++ {
		if data[start] != ',' {
			break
		}
	}

	for i := start; i < len(data); i++ {
		if data[i] == ',' {
			return i + 1, data[start:i], nil
		}
	}
	if atEOF && len(data) > start {
		return len(data), data[start:], nil
	}
	return 0, nil, nil
}

// 自定义分隔函数, 得不到最后一个token,为什么？
func TScanWithCustomSplit() {
	// input := "a,b,c,d"
	scanner := bufio.NewScanner(os.Stdin)
	// 自定义分隔符为逗号
	scanner.Split(func(data []byte, atEOF bool) (advance int, token []byte, err error) {
		fmt.Printf("Data: %s, atEOF: %v\n", string(data), atEOF)
		if atEOF && len(data) == 0 {
			return 0, nil, nil
		}
		if i := bytes.IndexByte(data, ','); i >= 0 {
			return i + 1, data[:i], nil
		}
		if atEOF {
			return len(data), data, nil
		}
		return 0, nil, nil
	})
	// scanner.Split(atComma)

	for scanner.Scan() {
		text := scanner.Text()
		if text == "exit" {
			break
		}
		fmt.Println("Token:", text)
	}

	if err := scanner.Err(); err != nil {
		fmt.Println("Error reading input:", err)
	}
}
