package filepaths

import (
	"fmt"
	"path/filepath"
	"strings"
)

func TFilePath() {
	fmt.Println("------------------")
	p := filepath.Join("dir1", "dir2", "filename.go")
	fmt.Println("joined path:", p)

	fmt.Println("joined path1:", filepath.Join("dir1//", "filename.jpg"))
	fmt.Println("joined path2:", filepath.Join("dir1//", "/filename.jpg"))
	fmt.Println("joined path3:", filepath.Join("dir1", "./filename.jpg"))
	fmt.Println("joined path4:", filepath.Join("dir1", "filename.jpg"))
	fmt.Println("joined path5:", filepath.Join("//dir1", "filename.jpg/"))

	fmt.Println("dir(path):", filepath.Dir(p))
	fmt.Println("base(path):", filepath.Base(p))

	fmt.Println("ext(path):", filepath.Ext(p))
	fmt.Println("ext(path1):", filepath.Ext("test.go"))
	fmt.Println("ext(path2):", filepath.Ext("test"))

	fmt.Println("isAbs(path):", filepath.IsAbs(p))
	fmt.Println("isAbs(path1):", filepath.IsAbs("/tmp/file"))
	fmt.Println("isAbs(path2):", filepath.IsAbs("tmp/file"))

	fmt.Println(strings.TrimSuffix("test.go", ".go"))
	fmt.Println(strings.TrimSuffix("test", ".go"))

	rel, err := filepath.Rel("dir1/dir2", "dir1/dir2/filename.go")
	if err != nil {
		panic(err)
	}
	fmt.Println("rel:", rel)

	rel, err = filepath.Rel("a/b", "a/c/t/file.go")
	if err != nil {
		panic(err)
	}
	fmt.Println("rel:", rel)

	rel, err = filepath.Rel("no_folder/b", "a/c/t/file.go")
	if err != nil {
		panic(err)
	}
	fmt.Println("rel:", rel)

}
