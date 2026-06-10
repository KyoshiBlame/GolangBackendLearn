package main

import (
	"fmt"
	"sync"
)

// почти тоже самое что и fanout, но данные не делятьяс, а дублируются в каналы.
func Tee[T any](inchannel <-chan T, in int) []<-chan T {
	outChannels := make([]chan T, in)
	for i := 0; i < in; i++ { //создаём каналы
		outChannels[i] = make(chan T)
	}
	go func() {
		for val := range inchannel {
			for i := 0; i < in; i++ {
				outChannels[i] <- val
			}
		}
		for _, chanel := range outChannels {
			close(chanel)
		}
	}()

	resChan := make([]<-chan T, in)
	for i := 0; i < in; i++ {
		resChan[i] = outChannels[i]
	}
	return resChan
}

func main() {
	channel := make(chan int)

	go func() {
		defer close(channel)
		for i := 1; i <= 10; i++ {
			channel <- i * i
		}
	}()

	wg := &sync.WaitGroup{}
	wg.Add(2)

	channels := Tee(channel, 2)
	go func() {
		defer wg.Done()
		for val := range channels[0] {
			fmt.Println("ch1: ", val)
		}
	}()
	go func() {
		defer wg.Done()
		for val := range channels[1] {
			fmt.Println("ch2: ", val)
		}
	}()
	wg.Wait()
}
