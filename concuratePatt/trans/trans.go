package main

import "fmt"

// декорирует значения
func transFunc[T any](ch <-chan T, action func(T) T) <-chan T {
	outChan := make(chan T)

	go func() {
		defer close(outChan)
		for number := range ch {
			outChan <- action(number)
		}
	}()

	return outChan
}

func main() {
	channel := make(chan int)

	go func() {
		defer close(channel)
		for i := 1; i <= 5; i++ {
			channel <- i
		}
	}()

	mul := func(val int) int {
		return val * val
	}
	for number := range transFunc(channel, mul) {
		fmt.Println(number)
	}
}
