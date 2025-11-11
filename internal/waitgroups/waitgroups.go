package waitgroups

import (
	"fmt"
	"sync"
	"time"
)

func worker(id int) {
	fmt.Printf("worker %d starting \n", id)
	time.Sleep(2 * time.Second)
	fmt.Printf("worker %d done \n", id)
}

func TWaitGroup() {
	fmt.Println("------------------------")
	tNow := time.Now()
	fmt.Println(tNow)
	var wg sync.WaitGroup
	for i := 1; i <= 5; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			worker(i)
		}()
	}

	wg.Wait()
	fmt.Println(time.Since(tNow))
}

// TODO: errgroup package
