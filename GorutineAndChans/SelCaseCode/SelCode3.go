package main

import (
	"fmt"
	"time"
)

func main() {
	ch := make(chan string, 1)
	ch2 := make(chan string)

	go func() {
		time.Sleep(1 * time.Second)
		ch <- "Hello"
		ch2 <- "World"
	}()

	select {
	case ss := <-ch:
		fmt.Println(ss)
	case <-time.After(0 * time.Second):
		select {
		case ss := <-ch2:
			fmt.Println(ss)
		}
	}
}
