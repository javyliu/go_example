package workerpools

import (
	"fmt"
	"time"
)

func worker(id int, jobs <-chan int, results chan<- int) {
	for j := range jobs {
		fmt.Println("worker", id, "started job", j)
		time.Sleep(time.Second)
		fmt.Println("worker", id, "finished job", j)
		results <- j * 2
	}
}

func TWorker() {
	const numJobs = 5
	jobs := make(chan int, numJobs)
	results := make(chan int, numJobs)

	timeNow := time.Now()
	fmt.Println("======")
	fmt.Println(timeNow)

	defer close(jobs)
	for w := range 3 {
		go worker(w+1, jobs, results)
	}

	for j := range numJobs {
		jobs <- j + 1

	}

	for r := range numJobs {
		fmt.Println("result id: ", r+1)
		<-results
	}

	fmt.Println("-----new jobs-----")
	for j := range numJobs {
		jobs <- j + 1

	}
	for r := range numJobs {
		fmt.Println("result id: ", r+1)
		<-results
	}
	fmt.Printf("took %s\n", time.Since(timeNow))
	fmt.Println("====")
}
