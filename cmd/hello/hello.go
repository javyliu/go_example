package main

import (
	"fmt"
)

// func main() {
// 	log.SetPrefix("Error: ")
// 	fmt.Println(time.Now())

// 	fmt.Println(quote.Glass())
// 	// log.SetFlags(0)
// 	names := []string{"javy", "javy2", "javy3"}
// 	messages, err := greetings.Hellos(names)
// 	if err != nil {
// 		log.Fatal(err)
// 	}
// 	fmt.Println(messages)
// }

type TType struct {
	UserName string
	Pwd      string
}

type Claim struct {
	Name string
	TType
}

func main() {
	k1 := Claim{
		Name:  "javy",
		TType: TType{UserName: "qmliu", Pwd: "2123"},
	}
	fmt.Println("Hello, 世界")
	fmt.Println(k1)
}
