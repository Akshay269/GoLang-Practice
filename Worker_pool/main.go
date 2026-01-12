package main

import (
	"fmt"
	"sync"
	"time"
	"math/rand"
)

func worker(id int, jobs <-chan int, results chan<- int, wg *sync.WaitGroup) {
	defer wg.Done()

	for job := range jobs {
		sleepDuration := time.Duration(rand.Intn(900)+100) * time.Millisecond
		fmt.Printf("Worker %d processing job %d\n", id, job)
		time.Sleep(sleepDuration)
		result :=job*2
		fmt.Printf("Worker %d completed job %d → result: %d\n", id, job, result)
        results <- result
	}
}

func main() {
	jobs := make(chan int, 10)
	results := make(chan int, 10)

	var wg sync.WaitGroup

	for i := 0; i <= 5; i++ { //Worker Pool 
		wg.Add(1) // ek ek karke goroutine bante jaa rhe h
		go worker(i, jobs, results, &wg) // each go routine is executing this function
	}

	for j := 1; j <= 20; j++ {
		jobs <- j
	}
	close(jobs)

	go func() {
		wg.Wait()
		close(results)
	}()
	//Why in a separate goroutine?
// Because wg.Wait() blocks!
// Main needs to collect results at the same time
// If we did wg.Wait() in main directly, we'd deadlock

	for result := range results {
		fmt.Println("Results", result)
	}

}
