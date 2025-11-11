package generics

import (
	"fmt"
	"iter"
	"slices"
)

func SlicesIndex[S ~[]E, E comparable](s S, e E) int {
	for i, v := range s {
		if v == e {
			return i
		}
	}
	return -1
}

type element[T any] struct {
	next *element[T]
	val  T
}

func (e *element[T]) String() string {
	return fmt.Sprintf("<next:%v, val:%v>", e.next, e.val)
}

// 定义了一个泛型双向链表（或带尾指针的单链表）的结构体，它使用了这前定义的节点类型
// head: 指向链表的第一个节点（头指针）
// tail: 指向链表的最后一个节点（尾指针）
type List[T any] struct {
	head, tail *element[T]
}

func (l *List[T]) All() iter.Seq[T] {
	return func(yield func(T) bool) {
		for e := l.head; e != nil; e = e.next {
			if !yield(e.val) {
				return // 如果yield返回false，则停止迭代
			}
		}
	}
}

func (l *List[T]) Push(v T) {
	if l.tail == nil {
		l.head = &element[T]{val: v}
		l.tail = l.head
	} else {
		l.tail.next = &element[T]{val: v}
		l.tail = l.tail.next
	}
	fmt.Printf("pushed, HEAD:  %v, TAIL: %v \n", l.head, l.tail)

}

func (l *List[T]) AllElements() []T {
	var elements []T
	for e := l.head; e != nil; e = e.next {
		elements = append(elements, e.val)
	}
	return elements
}

//命名返回值通常在以下情况有用：
/*
当返回值含义需要明确文档化时
当函数有多个返回路径且返回相同变量时
当返回值在函数开始时需要初始化时

*/
func getUser() (string, int) {
	return "foo", 42
}

func TGenerics() {
	var s = []string{"foo", "bar", "baz"}
	fmt.Println("index of baz:", SlicesIndex(s, "baz"))

	noreturn := SlicesIndex(s, "qux") // will return -1
	fmt.Println("index of qux:", noreturn)

	re := SlicesIndex(s, "bar")
	fmt.Println("index of bar:", re)

	lst := List[int]{}
	lst.Push(1)
	fmt.Println("---------1---------")
	fmt.Println(lst)
	lst.Push(2)
	fmt.Println("---------2---------")
	fmt.Println(lst)
	lst.Push(3)
	fmt.Println("---------3---------")
	fmt.Println(lst)
	fmt.Println("------------------")
	fmt.Println("list elements:", lst.AllElements())

	fmt.Println("===================")
	current := lst.head
	for current != nil {
		fmt.Printf("%v,", current.val)
		current = current.next
	}
	fmt.Println("\n-=-=-=-")
	for v := range lst.All() {
		fmt.Printf("%v \n", v)
	}

	all := slices.Collect(lst.All())
	fmt.Println("all elements collected:", all)
	v1, v2 := getUser()
	fmt.Println("getUser:", v1, v2)
}
