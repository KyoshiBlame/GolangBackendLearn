package main

import "fmt"

//ну типо фильрация

func filto[T any](channel <-chan T, action func(T) bool) <-chan T {
	chanOut := make(chan T)

	go func() {
		defer close(chanOut)
		for num := range channel {
			if action(num) {
				chanOut <- num
			}
		}
	}()
	return chanOut
}

func main() {
	channel := make(chan int)

	go func() {
		defer close(channel)
		for i := 1; i <= 10; i++ {
			channel <- i
		}
	}()

	act := func(num int) bool {
		return num%2 == 0
	}

	for val := range filto(channel, act) {
		fmt.Println(val)
	}

}
