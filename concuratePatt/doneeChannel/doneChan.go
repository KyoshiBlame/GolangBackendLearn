package main

import (
	"fmt"
	"time"
)

func process(channel <-chan struct{}) <-chan struct{} {
	outchan := make(chan struct{})

	go func() {
		defer close(outchan)

		for { //выполняется код и когда нужно мы закроем канал
			select {
			case <-channel:
				return
			default:
				fmt.Println("processing...")
				//process...
			}
		}
	}()

	return outchan
}

func main() {
	clChan := make(chan struct{})
	clDoneChan := process(clChan)
	time.Sleep(3 * time.Second)
	close(clChan)
	<-clDoneChan
	fmt.Println("termited")
}
