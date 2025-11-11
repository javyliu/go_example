package readingfiles

import (
	"bufio"
	"fmt"
	"io"
	"os"
)

func check(e error) {
	if e != nil {
		panic(e)
	}
}

func TReadingFiles() {
	f, err := os.ReadFile("data.txt")
	check(err)

	fmt.Println(string(f))

	f1, err := os.Open("data.txt")
	check(err)

	defer f1.Close()

	b1 := make([]byte, 5)
	n1, err := f1.Read(b1)
	check(err)
	fmt.Println("读取的长度：", n1)
	fmt.Println("读取的内容：", string(b1[:n1]))

	fmt.Println("----------使用偏移量-----------")
	o2, err := f1.Seek(15, 0)
	check(err)
	b2 := make([]byte, 21)
	n2, err := f1.Read(b2)
	check(err)
	fmt.Println("读取的长度：", n2)
	fmt.Println("读取的内容：", string(b2[:n2]))
	fmt.Println("偏移量：", o2)

	_, err = f1.Seek(3, io.SeekCurrent)
	check(err)

	b3 := make([]byte, 9)
	n3, err := f1.Read(b3)
	check(err)
	fmt.Println("读取的长度：", n3)
	fmt.Println("读取的内容：", string(b3[:n3]))

	b4 := make([]byte, 3)
	n4, err := io.ReadAtLeast(f1, b4, 3) // 读取至少3个字节(b4)
	check(err)
	fmt.Println("读取的长度：", n4)
	fmt.Println("读取的内容：", string(b4[:n4]))

	r4 := bufio.NewReader(f1)
	b5, err := r4.Peek(3)
	check(err)
	fmt.Println("读取的长度：", len(b5))
	fmt.Println("读取的内容：", string(b5))
}
