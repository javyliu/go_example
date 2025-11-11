package structembedding

import "fmt"

type base struct {
	num int
}

func (b base) describe() string {
	return fmt.Sprintf("base struct with num: %v", b.num)
}

type container struct {
	base // embedded struct
	str  string
}

type con1 struct {
	str string
}

func (c con1) describe() string {
	return fmt.Sprintf("con1 struct with str: %v", c.str)
}

func TEmbedding() {
	c := container{
		base: base{num: 42},
		str:  "Hello, World!",
	}
	fmt.Printf("co = {num :%v, str: %v}\n", c.num, c.str)
	fmt.Println("also num:", c.base.num)   // Accessing the embedded struct's field
	fmt.Println("describe:", c.describe()) // Calling the method from the embedded struct
	fmt.Println(c.describe())              // Calls the method from the embedded struct
	fmt.Println(c.str)                     // Accesses the field from the outer struct

	// 嵌入带有方法的结构体可用于将接口实现赋予其他结构体。
	// 在这里我们看到，一个container现在实现了describer接口，因为它嵌入了base。

	type describer interface {
		describe() string
	}

	var d describer = c                     // container implements describer
	fmt.Println("describer:", d.describe()) // Calls the method from the embedded struct

	var d1 describer = con1{str: "Hello, Con1!"} // con1 implements describer
	fmt.Println("describer:", d1.describe())     // Calls the method from con1
}
