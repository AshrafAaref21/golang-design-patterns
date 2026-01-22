package main

import (
	"fmt"
	"time"
)

func woker(id int, jobs chan int, results chan int) {
	for job := range jobs {
		fmt.Println("Worker", id, "started job", job)
		time.Sleep(time.Second)
		fmt.Println("Worker", id, "finished job", job)
		results <- job * 2
	}
}

const numJobs = 5

func main() {
	jobs := make(chan int, numJobs)
	results := make(chan int, numJobs)

	for i := 1; i <= 3; i++ {
		go woker(i, jobs, results)
	}

	for j := 1; j < numJobs; j++ {
		jobs <- j
	}

	for a := 1; a < numJobs; a++ {
		<-results
	}

	fmt.Println("Program is Finished.")
	time.Sleep(1 * time.Second)
}
