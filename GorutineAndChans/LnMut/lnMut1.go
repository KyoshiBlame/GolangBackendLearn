package main

import (
	"fmt"
	"sync"
)

var (
	cnt int32
	mu  sync.Mutex
)

func sd(wg *sync.WaitGroup) {
	defer wg.Done()
	mu.Lock() // горутина закрывает доступ к данным пока не закончит свои махинации
	cnt++
	mu.Unlock() // открывает данные для следеющих опериций
}

func main() {
	wg := &sync.WaitGroup{}
	for i := 1; i <= 1000; i++ {
		wg.Add(1)
		go sd(wg)
	}
	wg.Wait()
	fmt.Print(cnt)
}
