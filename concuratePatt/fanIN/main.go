package main

import (
	"fmt"
	"sync"
)

// fan-in это паттерн, который делает сбор из разных источников в один канал
// функция пигутся одинаково: принимаем канал и возвращаем
func mergeFunChans[T any](channels ...<-chan T) <-chan T {
	var wg sync.WaitGroup
	wg.Add(len(channels))

	outChannel := make(chan T)         //создаём выходной канал
	for _, channel := range channels { // запускаем работу в горутине
		go func() {
			defer wg.Done()
			for val := range channel {
				outChannel <- val
			}
		}()
	}
	go func() {
		wg.Wait()
		close(outChannel)
	}()
	return outChannel //возвращаем канал
}

func main() {
	ch1 := make(chan int)
	ch2 := make(chan int)
	ch3 := make(chan int)

	go func() {
		defer func() {
			close(ch1)
			close(ch2)
			close(ch3)
		}()
		for i := 1; i <= 10; i++ {
			ch1 <- i
			ch2 <- i + 2
			ch3 <- i + 3
		}
	}()

	for val := range mergeFunChans(ch1, ch2, ch3) {
		fmt.Println(val)
	}
}
