package main

import (
	"fmt"
	"time"
)

func main() {
	ss := make(chan int)
	go reco(ss)
	time.Sleep(1 * time.Second)
	ss <- 12

	fmt.Printf("Double num = %d\n", <-ss)
	fmt.Println("end")
}

func reco(ch chan int) {
	num := <-ch
	fmt.Println("num = ", num)
	ch <- num * num
}
