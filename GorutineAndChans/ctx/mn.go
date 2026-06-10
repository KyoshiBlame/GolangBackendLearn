package main

import (
	"context"
	"fmt"
	"math/rand"
	"time"
)

func Worker(ctx context.Context, workNum int, out chan<- int) {
	waitTime := time.Duration(rand.Intn(100)+10) * time.Millisecond
	fmt.Println(workNum, "worker sleep", waitTime)
	select {
	case <-ctx.Done():
		return
	case <-time.After(waitTime):
		fmt.Println("worker", workNum, "done")
		out <- workNum
	}
}

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	res := make(chan int, 1)

	go func() {
		for i := 1; i <= 10; i++ {
			go Worker(ctx, i, res)
		}
	}()

	fBy := <-res
	fmt.Println("res found by:", fBy)
	cancel()
	//time.Sleep(time.Second)
}
