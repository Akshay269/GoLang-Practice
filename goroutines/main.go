package main

import (
	"fmt"
	"time"
	"sync"
)

func sayHello(wg *sync.WaitGroup) {
	defer wg.Done()
	for i := 1; i <= 3; i++ {
		fmt.Println("Hello", i)
		time.Sleep(500 * time.Millisecond)
	}
}
func sayBye(wg *sync.WaitGroup) {
     defer wg.Done()
	for i := 1; i <= 3; i++ {
		fmt.Println("Bye", i)
		time.Sleep(500 * time.Millisecond)
	}
}

func main() {
	var wg sync.WaitGroup
	wg.Add(2)
	go sayHello(&wg)
	
	go sayBye(&wg)
	// time.Sleep(2 * time.Second)
	wg.Wait()
	fmt.Println("Main Finished")

}
