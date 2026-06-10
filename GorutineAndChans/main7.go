package main

import (
	"fmt"
	"sync"
)

func Fucto(n int) int {
	if n == 0 {
		return 0
	}
	res := 1
	for i := 1; i <= n; i++ {
		res *= i
	}
	return res
}

func Workder(task <-chan int, result chan<- int, wg *sync.WaitGroup) {
	defer wg.Done()
	for n := range task {
		result <- Fucto(n)
	}
}

func main() {
	ch1 := make(chan int, 10)
	ch2 := make(chan int, 10)

	var wg sync.WaitGroup

	wg.Add(3)
	for i := 0; i < 3; i++ {
		go Workder(ch1, ch2, &wg)
	}

	go func() {
		for i := 1; i <= 10; i++ {
			ch1 <- i
		}
		close(ch1)
	}()

	go func() {
		wg.Wait()
		close(ch2)
	}()

	res := make(map[int]bool)
	for i := range ch2 {
		res[i] = true
	}
	for i := range res {
		fmt.Println(i)
	}
}
