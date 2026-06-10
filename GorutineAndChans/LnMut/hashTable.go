package main

import (
	"fmt"
	"math/rand/v2"
	"sync"
)

func main() {
	var wg sync.WaitGroup
	var mu sync.RWMutex // для разграничения протички и записи

	cnt := 1000

	Htab := make(map[int]struct{})
	sl := []int{}
	for i := 0; i < cnt; i++ {
		sl = append(sl, rand.IntN(10))
	}

	channel := make(chan int, 10)

	for i := 0; i < cnt; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			mu.Lock()
			defer mu.Unlock()
			if _, ok := Htab[sl[i]]; !ok {
				Htab[sl[i]] = struct{}{}
				channel <- sl[i]
			}
		}()
	}
	go func() {
		wg.Wait()
		close(channel)
	}()
	for val := range channel {
		fmt.Println(val)
	}
}
