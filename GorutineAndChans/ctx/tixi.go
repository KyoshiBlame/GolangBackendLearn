package main

import (
	"context"
	"fmt"
	"math/rand"
	"sync"
	"time"
)

func main() {
	var (
		ch          = make(chan string, 1)
		winner      string
		service     = []string{"Yandex", "Maksim", "22-22-22", "Uber"}
		wg          sync.WaitGroup
		ctx, cancel = context.WithCancel(context.Background())
	)

	for _, s := range service {

		wg.Add(1)
		go func(ss string) {
			defer wg.Done()
			Search(ctx, ss, ch)
		}(s)

	}

	go func() {
		winner = <-ch
		cancel()
	}()

	wg.Wait()
	close(ch)
	fmt.Printf("Машина найдена в приложении: %s", winner)

}

func Search(ctx context.Context, index string, ch chan<- string) {
	time.Sleep(time.Duration(rand.Intn(100)+10) * time.Millisecond)
	for {
		select {
		case <-ctx.Done():
			fmt.Printf("Поиск в приложении: %s окончен\n", index)
			return
		default:
			ch <- index
			return
		}
	}
}
