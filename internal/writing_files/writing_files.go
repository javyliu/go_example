package writingfiles

import (
	"bufio"
	"fmt"
	"os"
)

func check(err error) {
	if err != nil {
		panic(err)
	}
}

func TWritingFiles() {
	d1 := []byte("hello\ngo\n")
	err := os.WriteFile("test.txt", d1, 0644)
	check(err)

	f, err := os.Create("test2.txt")
	check(err)

	defer f.Close()

	d2 := []byte{115, 111, 109, 101, 10}
	n2, err := f.Write(d2)
	check(err)
	fmt.Println("wrote", n2, "bytes")

	n3, err := f.WriteString("writes\n")
	fmt.Println("wrote", n3, "bytes")
	check(err)

	f.Sync()

	w := bufio.NewWriter(f)
	n4, err := w.Write([]byte("buffered\n"))
	fmt.Println("wrote", n4, "bytes")
	check(err)

	w.Flush()
}
