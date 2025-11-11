package sortings

import (
	"cmp"
	"fmt"
	"slices"
)

type Person struct {
	name string
	age  int
}

func (p *Person) String() string {
	return fmt.Sprintf("{%s %d}", p.name, p.age)
}

func TSortings() {
	fmt.Println("---------------------")
	strs := []string{"c", "a", "b"}
	slices.Sort(strs)
	fmt.Println("sorted strs:", strs)

	ints := []int{7, 2, 4}
	slices.Sort(ints)
	fmt.Println("ints:   ", ints)

	s := slices.IsSorted(ints)
	fmt.Println("is sorted? ", s)

	fmt.Println("------使用cmp.Compare来自定义排序函数--------------")

	fruites := []string{"peach", "banana", "kivi"}

	lenCmp := func(a, b string) int {
		return cmp.Compare(len(a), len(b))
	}

	slices.SortFunc(fruites, lenCmp)
	fmt.Println(fruites)

	people := []*Person{
		{name: "Jax", age: 37},
		{name: "TJ", age: 25},
		{name: "Alex", age: 72},
	}

	slices.SortFunc(people, func(a, b *Person) int {
		return cmp.Compare(b.age, a.age)
	})

	fmt.Println(people)
}
