package main

import (
	"fmt"
	"reflect"
)

// type User struct {
// 	Name string
// 	Age  int
// 	addr string
// }

// func main() {
// 	u := User{Name: "javy", Age: 18, addr: "Beijing"}
// 	t := reflect.TypeOf(u)
// 	v := reflect.ValueOf(u)

// 	fmt.Println("type:", t)
// 	fmt.Println("value:", v)

// 	for i := 0; i < t.NumField(); i++ {
// 		field := t.Field(i)
// 		value := v.Field(i)
// 		fmt.Printf("%6s: %v = %v, PkgPath: %v\n", field.Name, field.Type, value, field.PkgPath)
// 	}
// }

// 通用结构体打印函数
func PrintStruct(obj interface{}) {
	t := reflect.TypeOf(obj)
	v := reflect.ValueOf(obj)

	// 如果是指针，取到它指向的值
	if t.Kind() == reflect.Pointer {
		fmt.Println("---------is pointer---------")
		t = t.Elem()
		v = v.Elem()
	}

	// 检查是否是结构体
	if t.Kind() != reflect.Struct {
		fmt.Println("Not a struct")
		return
	}

	fmt.Printf("Struct: %s\n", t.Name())
	fmt.Println("Fields:")
	fmt.Println("------------------------------------------------")
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		value := v.Field(i)

		// 输出字段名、类型、值、标签
		fmt.Printf("%-10s | %-10s | %-10v | tag: %s\n",
			field.Name,
			field.Type.Kind(),
			value.Interface(),
			field.Tag,
		)
	}
	fmt.Println("------------------------------------------------")
}

// 示例结构体
type User struct {
	Name  string `json:"name"`
	Age   int    `json:"age"`
	Email string `json:"email"`
}

func main() {
	u := User{Name: "Alice", Age: 25, Email: "alice@example.com"}
	PrintStruct(u)
}
