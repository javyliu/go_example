package constants

import "fmt"

const s string = "constant"

func TConstants() {
	fmt.Println("--------------------Constants--------------------")
	fmt.Println(s)

	const n = 500000000
	const d = 3e20 / n
	fmt.Printf("d is: %v, and type is: %T\n", d, d)

	// A constant can be declared as a type.
	const a, b = 1, 2

	fmt.Printf("a is: %v, and type is: %T\n", a, a)
	fmt.Printf("b is: %v, and type is: %T\n", b, b)

	var c int = a + b
	fmt.Printf("c is: %v, and type is: %T\n", c, c)
	f := 3.14 * b
	fmt.Printf("f is: %v, and type is: %T\n", f, f)
	// A constant can be declared as a type.
	const (
		aa = iota // 0
		bb        // 1
		cc        // 2
	)
	fmt.Printf("aa is: %v, and type is: %T\n", aa, aa)
	fmt.Printf("bb is: %v, and type is: %T\n", bb, bb)
	fmt.Printf("cc is: %v, and type is: %T\n", cc, cc)
}
