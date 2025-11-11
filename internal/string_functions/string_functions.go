package stringfunctions

import (
	"fmt"
	"os"
	s "strings"
)

var p = fmt.Println

func TStringFunctions() {
	p("Contains:  ", s.Contains("test", "es"))
	p("Count:     ", s.Count("test", "t"))
	p("HasPrefix: ", s.HasPrefix("test", "te"))
	p("HasSuffix: ", s.HasSuffix("test", "st"))
	p("Index:     ", s.Index("test", "e"))
	p("Join:      ", s.Join([]string{"a", "b"}, "-"))
	p("Repeat:    ", s.Repeat("a", 5))
	p("Replace:   ", s.Replace("foo", "o", "0", -1))
	p("Replace:   ", s.Replace("foo", "o", "0", 1))
	p("Split:     ", s.Split("a-b-c-d-e", "-"))
	p("ToLower:   ", s.ToLower("TEST"))
	p("ToUpper:   ", s.ToUpper("test"))
}

type point struct {
	x, y int
}

func TStringFormat() {
	p := point{1, 2}
	fmt.Printf("struct1: %v\n", p)
	fmt.Printf("struct2: %+v\n", p)
	fmt.Printf("struct3: %#v\n", p)
	fmt.Printf("struct type: %T\n", p)

	fmt.Printf("bool: %t\n", true)
	fmt.Printf("int: %d\n", 123)
	fmt.Printf("bin: %b\n", 14)
	fmt.Printf("char: %c\n", 33)
	fmt.Printf("hex: %x\n", 456)
	fmt.Printf("float1: %f\n", 78.9)

	fmt.Printf("float2: %e\n", 123400000.0)
	fmt.Printf("float3: %E\n", 123400000.0)
	fmt.Printf("float4: %g\n", 123400000.0)
	fmt.Printf("float5: %G\n", 123400000.0)

	fmt.Printf("str1: %s\n", "\"string\"")
	fmt.Printf("%%q string: %q\n", "\"string\"")
	fmt.Printf("hex is: %x\n", "hex this")
	fmt.Printf("pointer: %p\n", &p)

	fmt.Printf("%%6d: |%6d|\n", 12)
	fmt.Printf("%%6.2f: |%6.2f|\n", 1.2)
	fmt.Printf("%%-6.2f: |%-6.2f|\n", 1.2)
	fmt.Printf("%%6s: |%6s|\n", "foo")

	fmt.Printf("%%+v: |%+v|\n", fmt.Errorf("error"))
	fmt.Printf("%%v: |%v|\n", fmt.Errorf("error"))

	s := fmt.Sprintf("a %s", "string")
	fmt.Printf("s: %q\n", s)

	fmt.Fprintf(os.Stderr, "an %s\n", "error")
}
