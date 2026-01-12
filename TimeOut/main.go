package main


import (
	"fmt"
	"context"
	"time"
)

func slowOperation(ctx context.Context) error {
	select{
	 case <-time.After(2*time.Second):
		fmt.Println("operation completed")
		return nil
	 case <-ctx.Done(): //timeout / cancellation
	    fmt.Printf("Operation cancelled/timeouted %v",ctx.Err())
		return ctx.Err()
	}

}
func main(){
   ctx,cancel:=context.WithTimeout(context.Background(),3*time.Second)
   defer cancel()

   fmt.Println("Starting operation with 3 second timeout")
   err:=slowOperation(ctx)

   if err != nil{
	fmt.Printf("failed %v",err)
   }
}