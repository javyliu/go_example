package atomiccounters

import (
	"fmt"
	"sync"
	"sync/atomic"
)

func TAtomicCounters() {
	var ops atomic.Uint64
	var wg sync.WaitGroup

	for j := range 50 {
		wg.Add(1)

		go func(id int) {
			defer wg.Done()
			for i := range 100 {
				ops.Add(1)
				fmt.Println("curid:", id, " atomic int:", i, "cur ops:", ops.Load())
			}
		}(j)
	}

	wg.Wait()

	fmt.Println("ops:", ops.Load())
}
