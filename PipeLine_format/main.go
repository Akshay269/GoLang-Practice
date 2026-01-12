package main

import (
	"fmt"
)

// TODO: Implement these three functions

// 1. generator: sends numbers 1 to n into a channel
func generator(n int) <-chan int {

	chan1 := make(chan int, 10)
	go func() { //here we are making go routine
		defer close(chan1) //always close the channel
		for i := 1; i <= n; i++ {
			chan1 <- i
		}
		// close(chan1)
	}()

	return chan1
}

func filter(input <-chan int) <-chan int {
	chan2 := make(chan int, 10)
	go func() {
		defer close(chan2)
		for num2 := range input {
			if num2%2 == 0 {
				chan2 <- num2
			}
		}
	}()
	return chan2
}

// 2. squarer: receives numbers, squares them, sends to new channel
func squarer(input <-chan int) <-chan int {

	chan3 := make(chan int, 10)
	go func() {
		defer close(chan3)
		for num := range input {
			chan3 <- num * num
		}
		// close(chan2)
	}()

	return chan3
}

// 3. printer: receives numbers and prints them
func printer(input <-chan int) {

	for num2 := range input {
		fmt.Println(num2)
	}
}

func main() {
	// TODO: Connect the pipeline
	// generator(10) → squarer() → printer()

	numbers := generator(10) //we did not create go routine here , we made it inside function as it will not block our main go routine.
	filterednums:=filter(numbers)
	squares := squarer(filterednums)
	printer(squares)

	fmt.Println("Pipeline complete!")
}
