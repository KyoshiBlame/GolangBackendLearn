package main

import (
	"context"
	"fmt"
	"time"
)

func boo(ctx context.Context, id int) {
	for {
		select {
		case <-ctx.Done():
			fmt.Printf("boo #%d finished\n", id)
			return

		default:
			fmt.Println("Boo processing...")
		}
	}
}

func foo(ctx context.Context, id int) {
	for {
		select {
		case <-ctx.Done():
			fmt.Printf("foo #%d finished\n", id)
			return

		default:
			fmt.Println("Foo processing...")
		}
	}
}

func main() {
	parentCtx, cancel := context.WithCancel(context.Background())
	childCtx, childCancel := context.WithCancel(parentCtx)
	go func() {
		for i := 0; i < 10; i++ {
			go boo(childCtx, i+1)
		}
	}()

	go func() {
		for i := 0; i < 10; i++ {
			go foo(childCtx, i+1)
		}
	}()

	time.Sleep(1 * time.Second)
	childCancel()
	time.Sleep(1 * time.Second)
	cancel()

}
