package main

import (
	"fmt"
	"time"
)

func main() { //используется без остановки. Чаще всего используется для сбора метрик/данных. Используют если останавливать его не собираются.
	c := time.Tick(time.Second)
	i := 0
	for timeTick := range c {
		i++
		fmt.Println("step", i, "time", timeTick)
		if i > 4 {
			break
		}
	}
}
