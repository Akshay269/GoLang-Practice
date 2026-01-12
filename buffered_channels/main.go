package main

import (
	"fmt"
	"time"
)

func producer(channel chan<- int){
	for i:=1;i<=5;i++ {
       channel <- i
	   time.Sleep(500 * time.Millisecond)
	}
	close(channel)
   
}

func consumer(channel <-chan int){
	for val :=range channel{
		fmt.Println("Consumer",val)
		time.Sleep(500*time.Millisecond)
	}
}
func main(){
	ch := make(chan int,2)

	go producer(ch)
	consumer(ch)

	// ch <- 1
	// ch <- 2
	// // ch <- 3

	// fmt.Println(<-ch)
	// fmt.Println(<-ch)


}