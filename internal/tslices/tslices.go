package tslices

import (
	"fmt"
	"slices"
)

func TSlices() {
	var s []string
	fmt.Println("uninit:", s, s == nil, len(s) == 0)

	s = make([]string, 3)
	fmt.Println("emp:", s, "is_nil:", s == nil, "len:", len(s), "cap:", cap(s))

	s[0] = "a"
	s[1] = "b"
	s[2] = "c"
	fmt.Println("set:", s, "get:", s[2], "len:", len(s), "cap:", cap(s))

	s = append(s, "d")
	s = append(s, "e", "f")
	fmt.Println("apd:", s, "len:", len(s), "cap:", cap(s))
	s = append(s[:2], s[3:]...) // 删除索引为2的元素
	fmt.Println("del:", s, "len:", len(s), "cap:", cap(s))

	t := append(s, "g", "h", "i")
	fmt.Println("appended:", t, "len:", len(t), "cap:", cap(t))

	c := make([]string, len(s))
	copy(c, s) // 复制切片s到切片c
	fmt.Println("cpy:", c, "len:", len(c), "cap:", cap(c))
	// fmt.Println("s == c:", s == c) // 比较两个切片是否相等, 不能这么用
	// fmt.Println("s == t:", s == t) // 比较两个切片是否相等，结果为false，因为t比s多了元素
	fmt.Println("s == c:", slices.Equal(s, c)) // 使用slice.Equal函数比较两个切片是否相等
}
