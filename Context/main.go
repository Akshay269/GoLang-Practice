package main

import(
	"context"
	"fmt"
	"time"
)

func worker(ctx context.Context,id int){
	for{
		select{
         case <-ctx.Done():
            fmt.Printf("stopping %d,error %v\n",id,ctx.Err())
            return
         default:
            fmt.Printf("worker %d working\n",id)
            time.Sleep(500*time.Millisecond)
      
		}
      
	}
}

func main(){
   ctx,cancel:=context.WithCancel(context.Background())
   //ctx -> new context , cancel -> function that signals cancellation

   go worker(ctx,1)
   go worker(ctx,2)
   go worker(ctx,3)

   time.Sleep(2*time.Second)

   fmt.Println("Cancelling")
   cancel()

   time.Sleep(1*time.Second)

   fmt.Println("Done")
}