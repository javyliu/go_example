package loop

import "fmt"

func TLoop() {

	fmt.Println("--------------------Loop--------------------")
	i := 1
	for i <= 3 {
		fmt.Println(i)
		i += 1
	}

	for j := 0; j < 3; j++ {
		fmt.Println("j is:", j)
	}

	for i := range 3 {
		fmt.Println("range i is:", i)
	}

	for {
		fmt.Println("Infinite loop")
		break // To prevent an infinite loop, we break out of it.
	}

	for n := range 6 {
		if n%2 == 0 {
			fmt.Println("Skipping even number:", n)
			continue // Skip the rest of the loop for this iteration
		}
		fmt.Println("n is:", n)
	}
}
