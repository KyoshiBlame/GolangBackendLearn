package main

import (
	"fmt"
	"time"
)

// shutdown
func main() {
	m := make(chan bool)

	go func() {
		for {
			select {
			case <-m: // как только select получит результат с канала(close), то сразу прекратит работу.
				fmt.Println("Work ended")
			default:
				fmt.Println("Work running")
				time.Sleep(10 * time.Second)
			}
		}
	}()
	time.Sleep(2 * time.Second)
	close(m)
}
