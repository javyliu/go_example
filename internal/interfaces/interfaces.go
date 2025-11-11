package interfaces

import (
	"fmt"
	"math"
)

type geometry interface {
	area() float64
	perim() float64
}

type rect struct {
	width, height float64
}
type circle struct {
	radius float64
}

// 在*rect 和 *circle类型指针上实现geometry接口,意味着在使用接口参数时必须传递指针类型
// 结构体上调指针转换时其优先级较弱，所以要加上括号
func (r *rect) area() float64 {
	return r.width * r.height
}
func (r *rect) perim() float64 {
	return 2 * (r.width + r.height)
}

func (r *rect) String() string {
	return fmt.Sprintf("Rectangle: width=%.2f, height=%.2f", r.width, r.height)
}

func (c *circle) area() float64 {
	return math.Pi * c.radius * c.radius
}
func (c *circle) perim() float64 {
	return 2 * math.Pi * c.radius
}

func measure(g geometry) {
	fmt.Println(g)
	fmt.Println(g.area())
	fmt.Println(g.perim())
}

func detectCircle(g geometry) {
	if c, ok := g.(*circle); ok {
		fmt.Println("Circle detected with radius:", c.radius)
	} else {
		fmt.Println("Not a circle")
	}
}

func TInterfaces() {
	fmt.Println("-----------------------------------")
	r := rect{width: 3, height: 4}
	c := circle{radius: 5}

	s := &rect{width: 6, height: 8}
	// the following two lines are equivalent
	fmt.Println(s.area())
	fmt.Println((*s).area())

	// the following two lines are equivalent
	fmt.Println(r.String())
	fmt.Println((&r).String())
	fmt.Println("Rectangle:")
	measure(&r)
	detectCircle(&r)

	fmt.Println("Circle:")
	fmt.Println((&c).area())
	fmt.Println(c.area())
	measure(&c)
	detectCircle(&c)

	// 使用接口类型的切片存储不同的几何形状
	shapes := []geometry{&r, &c}
	for _, shape := range shapes {
		measure(shape)
		shape.perim()
		detectCircle(shape)

	}
}
