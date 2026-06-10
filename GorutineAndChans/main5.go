package main

import (
	"fmt"
	"sync"
	"time"
)

func gott(wg *sync.WaitGroup, id int) {
	defer wg.Done()
	for i := 1; i <= 5; i++ {
		fmt.Printf("Goroutine %d: %d \n", id, i)
		time.Sleep(1 * time.Second)
	}
}

func main() {
	var wg sync.WaitGroup
	for id := 1; id <= 3; id++ {
		go gott(&wg, id)
		wg.Add(1) //add вызывается 1 раз для безопасноти не боясь что какая то горутина не волнится

	}
	wg.Wait()
	fmt.Println("All goroutines finished")
}
