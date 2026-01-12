package main

import (
	"fmt"
	"time"
)

func main() {
	ch1 := make(chan string)
	ch2 := make(chan string)

	go func() {
		time.Sleep(1 * time.Second)
		ch1 <- "from channel 1"
		time.Sleep(1 * time.Second)
	}()

	go func() {
		time.Sleep(1 * time.Second)
		ch2 <- "frm channel 2"
		time.Sleep(1 * time.Second)
	}()

	//   for range 2 {
	// 	select { //handles only one communication per execution, that's why looping is necessary
	// 	case msg1:= <-ch1:
	// 		fmt.Println(msg1)
	// 	case msg2:= <-ch2:
	// 		fmt.Println(msg2)

	//   }

	for range 2 {
		select {
		case msg1 := <-ch1:
			fmt.Println(msg1)
		case msg2 := <-ch2:
			fmt.Println(msg2)
		// case <-time.After(1 * time.Second): //fires at 2 second
		// 	fmt.Println("Timeout")
		// }
		default:
			fmt.Println("Message complete")

		}
	}

}
