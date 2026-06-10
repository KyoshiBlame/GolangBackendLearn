package main

import (
	"fmt"
	"time"
)

func main() {
	ch := make(chan string)

	go func() {
		time.Sleep(2 * time.Second)
		ch <- "Resoso"
	}()

	select {
	case msg := <-ch:
		fmt.Println(msg)
	case <-time.After(3 * time.Second): //если инфа не пришла за 1 секунду, то выполняется это строка
		fmt.Println("Timeout")
	}
}
