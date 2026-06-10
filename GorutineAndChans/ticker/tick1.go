package main

import (
	"fmt"
	"time"
)

func main() {
	ticker := time.NewTicker(1 * time.Second) //каждую секунду отправляет данные о времени
	i := 0
	for tick := range ticker.C {
		i++
		fmt.Println("step", i, "time", tick)
		if i > 4 {
			ticker.Stop()
			break
		}
	}
	fmt.Println("total", i)
	return
}
