package directories

import (
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

func check(e error) {
	if e != nil {
		panic(e)
	}
}

func TDirectories() {
	fmt.Println("--------------------------")
	err := os.Mkdir("subdir", 0755)
	check(err)
	defer os.RemoveAll("subdir")

	createEmptyFile := func(name string) {
		d := []byte("")
		check(os.WriteFile(name, d, 0644))
	}

	createEmptyFile("subdir/file1")
	createEmptyFile("subdir/file2")
	createEmptyFile("subdir/file3")

	err = os.MkdirAll("subdir/parent/child", 0755)
	check(err)

	c, err := os.ReadDir("subdir/parent")
	check(err)
	fmt.Println("Listing subdir/parent")
	for _, entry := range c {
		fmt.Println("\t", entry.Name(), ", is a directory? ", entry.IsDir())
	}

	err = os.Chdir("subdir/parent/child")
	check(err)

	createEmptyFile("childFile1")
	createEmptyFile("childFile2")
	createEmptyFile("childFile3")

	c, err = os.ReadDir(".")
	check(err)
	fmt.Println("Listing subdir/parent/child")
	for _, entry := range c {
		fmt.Println("\t", entry.Name(), ", is a directory? ", entry.IsDir())
	}

	err = os.Chdir("../../..")
	check(err)

	fmt.Println("visting subdir")
	err = filepath.WalkDir("subdir", visit)
	check(err)

	time.Sleep(20 * time.Second)

}

func TTemp() {
	fmt.Println("--------------------------")
	f, err := os.CreateTemp("", "sample")
	check(err)
	fmt.Println("Temp file name: ", f.Name())
	defer func() {

		f.Close()
		os.Remove(f.Name())
	}()

	_, err = f.Write([]byte("hello"))
	check(err)

	out1, err := exec.Command("cat", f.Name()).CombinedOutput()
	check(err)
	fmt.Println("Temp file content: ", string(out1))

	dname, err := os.MkdirTemp("", "sampledir")
	check(err)
	fmt.Println("Temp dir name: ", dname)
	defer os.RemoveAll(dname)

	fname := filepath.Join(dname, "file1")
	err = os.WriteFile(fname, []byte("我是中国人，ydskjdfdfkj"), 0644)
	check(err)

	fmt.Println("Temp file name: ", fname)
	out2, err := exec.Command("cat", fname).CombinedOutput()
	check(err)
	fmt.Println("Temp file content: ", string(out2))

	out, err := exec.Command("ls", "-l", dname).CombinedOutput()
	check(err)
	fmt.Println(string(out))
	time.Sleep(20 * time.Second)
}

func visit(p string, d fs.DirEntry, err error) error {
	if err != nil {
		return err
	}
	fmt.Println(p, d.Name(), d.IsDir())
	return nil
}
