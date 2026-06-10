package main

import (
	"fmt"
	"sync"
)

//из одного канала поток данных делиться на несколько

func FnOut[T any](inchannel <-chan T, in int) []<-chan T {
	outChannels := make([]chan T, in)
	for i := 0; i < in; i++ { //создаём каналы
		outChannels[i] = make(chan T)
	}
	go func() {
		idx := 0
		for val := range inchannel {
			outChannels[idx] <- val
			idx = (idx + 1) % in
		}

		for _, ch := range outChannels {
			close(ch)
		}
	}()

	resChan := make([]<-chan T, in)
	for i := 0; i < in; i++ {
		resChan[i] = outChannels[i]
	}
	return resChan
}

func main() {
	OniChan := make(chan int)

	go func() {
		defer close(OniChan)
		for i := 0; i < 10; i++ {
			OniChan <- i
		}
	}()

	SpChannel := FnOut(OniChan, 3)

	var wg sync.WaitGroup

	wg.Add(3)
	go func() {
		defer wg.Done()
		for val := range SpChannel[2] {
			fmt.Println("ch3: ", val)
		}
	}()
	go func() {
		defer wg.Done()
		for val := range SpChannel[0] {
			fmt.Println("ch1: ", val)
		}
	}()

	go func() {
		defer wg.Done()
		for val := range SpChannel[1] {
			fmt.Println("ch2: ", val)
		}
	}()
	wg.Wait()
}
