package regularexpressions

import (
	"bytes"
	"fmt"
	"regexp"
)

func TRegularExpressions() {
	match, _ := regexp.MatchString("p([a-z]+)ch", "peach")
	fmt.Println("match:", match)

	r, _ := regexp.Compile("p([a-z]+)ch")
	fmt.Println("match:", r.MatchString("pesdff"))

	fmt.Println(r.FindString("peach punch"))
	fmt.Println("idx:", r.FindStringIndex("peach punch"))

	fmt.Println("FindStringSubmatch:", r.FindStringSubmatch("peach punch"))
	fmt.Println("FindStringSubmatchIndex:", r.FindStringSubmatchIndex("peach punch"))
	fmt.Println("FindAllString:", r.FindAllString("peach punch", -1))
	fmt.Println("FindAllString:", r.FindAllString("peach punch", 2))
	fmt.Println("FindAllStringIndex:", r.FindAllStringIndex("peach punch", -1))
	fmt.Println("FindAllStringSubmatch:", r.FindAllStringSubmatch("peach punch", -1))
	fmt.Println("FindAllStringSubmatchIndex:", r.FindAllStringSubmatchIndex("peach punch", -1))
	fmt.Println("ReplaceAllString:", r.ReplaceAllString("peach punch", "jelly"))
	fmt.Println("ReplaceAllLiteralString:", r.ReplaceAllLiteralString("peach punch", "jelly"))
	fmt.Println("Split:", r.Split("adfdsa peach rgr adsf", -1))

	in := []byte("a peach")
	out := r.ReplaceAllFunc(in, bytes.ToUpper)
	fmt.Println("ReplaceAllFunc:", string(out))

}
