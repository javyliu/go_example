package randomnumbers

import (
	"fmt"
	"math/rand"
	"strconv"
)

func TRandomNumbers() {
	fmt.Println("-----------------------------")
	fmt.Printf("rand.Intn(100) = %v\n", rand.Intn(100))
	fmt.Printf("rand.Int63n(100) = %v\n", rand.Int63n(100))
	fmt.Printf("rand.Float64() = %v\n", rand.Float64())
	fmt.Printf("rand.Float32() = %v\n", rand.Float32())

	s2 := rand.New(rand.NewSource(42))
	fmt.Println(s2.Intn(100))
	fmt.Println(s2.Intn(200))

	fmt.Println("------------number parsing go-----------------")

	f, _ := strconv.ParseFloat("1.234", 64)
	fmt.Println(f)
	i, _ := strconv.ParseInt("123", 0, 64)
	fmt.Println(i)
	k, _ := strconv.Atoi("234")
	fmt.Println(k)

	_, err := strconv.Atoi("not a number")
	if err != nil {
		fmt.Println(err)
	}

}
