package main

import (
	"fmt"
	"sync"
	"time"
)

func chrollo(ch chan int, wg *sync.WaitGroup) {
	num := <-ch
	fmt.Println("Chroolo accept: ", num)
	time.Sleep(10 * time.Second)
	ch <- num * num
	wg.Done()
}

func main() {
	var wg sync.WaitGroup

	wg.Add(3) // кол-во горитин которые ждёт main
	work := func(id int) {
		fmt.Printf("work id = %d start\n", id)
		time.Sleep(2 * time.Second)
		fmt.Printf("work id = %d end\n", id)
		wg.Done() //отнимает из add -1 говоря что 1 горутина закончила выполнение
	}

	go work(1)
	go work(2)

	popa := make(chan int)

	go chrollo(popa, &wg)

	popa <- 10

	fmt.Printf("Chrollo return: %d\n", <-popa)

	wg.Wait() //ждёт пока выполнятся все горутины, чтобы деблокировать main и позволить ему работать дальше.
	fmt.Println("All goroutines finished")
}
