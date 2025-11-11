package embeddirective

import (
	"embed"
	"fmt"
	"net/http"
)

//go:embed folder/single_file.txt
var fileString string

//go:embed folder/single_file.txt
var fileBytes []byte

//go:embed folder/single_file.txt
//go:embed folder/*.hash
var folder embed.FS

func TEmbedDirective() {
	fmt.Println("-----------------------------")
	fmt.Println("fileString:", fileString)
	fmt.Println("fileBytes:", fileBytes)
	fmt.Println("folder:", folder)

	content1, _ := folder.ReadFile("folder/file1.hash")
	fmt.Println("file1.hash content:", string(content1))

	content2, _ := folder.ReadFile("folder/file2.hash")
	fmt.Println("file2.hash content:", string(content2))
}

//go:embed public/*
var website embed.FS

func TServerFile() {
	fmt.Println("-----------------------------")
	http.Handle("/", http.FileServer(http.FS(website)))

	http.ListenAndServe(":8080", nil)
}
