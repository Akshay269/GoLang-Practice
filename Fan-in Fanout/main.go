package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

func generator(n int) <-chan int {
	out := make(chan int, 20)

	go func() {
		defer close(out)
		for i := 1; i <= n; i++ {
			out <- i
		}
	}()
	return out
}

// 2. Worker - processes numbers (squares them)
func worker(id int, jobs <-chan int) <-chan int {
	out := make(chan int)
	go func() {
		for job := range jobs {
			// Simulate work with random sleep
			sleepTime := time.Duration(rand.Intn(500)+100) * time.Millisecond
			fmt.Printf("Worker %d processing %d (sleeping %v)\n", id, job, sleepTime)
			time.Sleep(sleepTime)

			result := job * job
			fmt.Printf("Worker %d completed %d → %d\n", id, job, result)
			out <- result
		}
		close(out)
	}()
	return out
}

func merge(channels ...<-chan int) <-chan int {
	// YOUR CODE HERE
	// Hint: You'll need a WaitGroup and a goroutine for each input channel
	out := make(chan int, 20)
	var wg sync.WaitGroup
	for _,channel := range channels {
		wg.Add(1)
		go func( c <-chan int) {
            defer wg.Done()

			for val:=range c{
				out <- val
			}
		}(channel)
	}
	
	go func(){
		wg.Wait()
		close(out)
	}()

	return out
}

func main() {

	jobs := generator(20)

	// Step 2: Fan-out to 3 workers
	// TODO: Create 3 workers that all read from the same jobs channel
	worker1 := worker(1, jobs)
	worker2 := worker(2, jobs)
	worker3 := worker(3, jobs)

	// Step 3: Fan-in - merge worker outputs
	// TODO: Use merge function to combine all worker outputs
	results := merge(worker1, worker2, worker3)

	// Step 4: Print results
	// TODO: Range over merged channel and print results
	for result := range results {
		fmt.Println("Result:", result)
	}

}
