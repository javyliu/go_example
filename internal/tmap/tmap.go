package tmap

import (
	"fmt"
	"maps"
)

func TMap() {

	fmt.Println("------------------------------------------------------")
	m := make(map[string]int)
	m["a"] = 1
	m["b"] = 2
	m["c"] = 3

	fmt.Println("Map:", m)
	for key, value := range m {
		fmt.Printf("Key: %s, Value: %d\n", key, value)
	}

	fmt.Println("Length of map:", len(m))
	fmt.Println("no key value f:", m["f"])

	delete(m, "b")
	fmt.Println("After deletion:", m)
	fmt.Println("Length of map after deletion:", len(m))

	k1, ok := m["a"]
	fmt.Println("Key 'a' exists:", ok, "Value:", k1)
	if k2, ok := m["b"]; ok {
		fmt.Println("Key 'b' exists:", ok, "Value:", k2)
	} else {
		fmt.Println("Key 'b' does not exist")
	}

	fmt.Println("map is:", m)

	m1 := map[string]int{"a": 1, "c": 3}

	if maps.Equal(m, m1) {
		fmt.Println("Maps are equal")
	} else {
		fmt.Println("Maps are not equal")
	}

}
