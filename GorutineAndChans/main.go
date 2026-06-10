package main

import (
	"fmt"
	"time"
)

func Reso(n int) {
	res := 0
	for i := 0; i <= n; i++ {
		res += i
	}
	fmt.Println(n, "-", res)
}

func main() {
	//var vod int
	for i := 0; i <= 5; i++ {
		go Reso(i)
	}
	time.Sleep(1 * time.Second)
}
