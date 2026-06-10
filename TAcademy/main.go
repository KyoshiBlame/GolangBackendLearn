package main

import (
	"fmt"
	"time"
)

func workerpool(cnt int) {

	for i := 0; i < cnt; i++ {
		go func() {
			fmt.Print(i)
		}()
	}
}

func main() {
	workerpool(10)
	time.Sleep(time.Second * 4)
}
