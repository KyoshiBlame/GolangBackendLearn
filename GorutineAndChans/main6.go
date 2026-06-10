package main

import (
	"fmt"
	"sync"
)

func Gen(ch chan<- int) {
	for i := 1; i <= 10; i++ {
		ch <- i
	}
	close(ch)
}

func Filt(in <-chan int, out chan<- int, wg *sync.WaitGroup) {
	defer wg.Done()
	for i := range in {
		if i%2 == 0 {
			out <- i
		}
	}
	close(out)
}

func Qarry(in <-chan int, wg *sync.WaitGroup) {
	defer wg.Done()
	for i := range in {
		fmt.Println(i * i)
	}
}

func main() {

	var wg sync.WaitGroup

	ch1 := make(chan int)
	ch2 := make(chan int)

	wg.Add(2)

	go Gen(ch1)
	go Filt(ch1, ch2, &wg)
	go Qarry(ch2, &wg)

	wg.Wait()
	fmt.Println("main end")
}
