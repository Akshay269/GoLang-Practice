package main

import "fmt"

// import "fmt"
func calculateSquareNum(num int,answerChan chan int){
    square:=num*num
	answerChan <- square //sending
}

func main(){
	// ch:=make(chan string)
	// ch <- "Hello"

	// go func(){
	// 	ch<-"Hello from goroutine"
	// }()
     

	// msg:=<-ch
	// fmt.Println(msg)


   answerChan:=make(chan int)

   go calculateSquareNum(6,answerChan)

   answer:=<-answerChan // receiving

   fmt.Println(answer)


}

