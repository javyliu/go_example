package runes

import (
	"fmt"
	"unicode/utf8"
)

func TRunes() {
	fmt.Println("----------------------")
	const s = "中国人"

	fmt.Println("len:", len(s))

	for i := 0; i < len(s); i++ {
		fmt.Printf("0x%x,", s[i])
	}
	fmt.Println()

	for _, v := range s {
		fmt.Printf("%v -> %x  ", v, v)
	}
	fmt.Println()

	for i, runeValue := range s {
		fmt.Printf("%#U starts at %d\n", runeValue, i)
	}

	fmt.Println("Using DecodeRuneInString")

	for i, w := 0, 0; i < len(s); i += w {
		runeValue, width := utf8.DecodeRuneInString(s[i:])
		fmt.Printf("value is: %v, %#U starts at %d\n", runeValue, runeValue, i)
		w = width
	}

	fmt.Println("rune count:", utf8.RuneCountInString(s))
	fmt.Println(string([]byte{0xe4, 0xb8, 0xad, 0xe5, 0x9b, 0xbd, 0xe4, 0xba, 0xba}))
}
