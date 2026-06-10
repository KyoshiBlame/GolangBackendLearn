package main

//выполняется быстрее чем мьютекс, но работает не со всеми типаи данных
import (
	"fmt"
	"sync"
	"sync/atomic"
)

var (
	s int32
)

func ds(wg *sync.WaitGroup) {
	defer wg.Done()
	atomic.AddInt32(&s, 1)
}

func main() {
	wg := &sync.WaitGroup{}
	for i := 1; i <= 1000; i++ {
		wg.Add(1)
		go ds(wg)
	}
	wg.Wait()
	fmt.Print(s)
}
