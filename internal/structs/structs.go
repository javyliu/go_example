package structs

import "fmt"

type Person struct {
	name string
	age  int
}

func NewPerson(name string) *Person {
	p := Person{name: name}
	p.age = 42
	return &p
}

func TStructs() {
	fmt.Println("-----------------------")

	fmt.Println(Person{"Alice", 30})               // Struct literal
	fmt.Println(Person{name: "Bob", age: 25})      // Named fields
	fmt.Println(&Person{name: "Charlie", age: 35}) // Pointer to struct
	fmt.Println(NewPerson("Dave"))                 // Using constructor function

	s := Person{name: "Eve", age: 28}
	fmt.Println(s.name) // Accessing field
	fmt.Println(s.age)  // Accessing field
	s.age = 51
	fmt.Println(s.age) // Modifying field

	dog := struct {
		name   string
		isGood bool
	}{"Rex", true} // Anonymous struct
	fmt.Println(dog) // Printing anonymous struct
}
