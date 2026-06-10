package main

import (
	"context"
	"fmt"
	"math/rand"
	"time"
)

type winner struct {
	name      string
	totalTime time.Duration
}

func main() {
	var (
		ctx, cancel = context.WithCancel(context.Background())
		//wg          sync.WaitGroup
		ch = make(chan winner)

		player = map[string]string{
			"Ferrari":  "Leclerc Charles",
			"Red Bull": "Max Verstappen",
			"Mclaren":  "Lando Norris",
			"Apx":      "Sonny Hayes",
		}
	)
	for _, j := range player {
		go func(pilot string) {
			ch <- Raceng(ctx, j)
		}(j)
	}
	go func() {
		cancel()
		close(ch)
	}()

	fmt.Printf("Победитель гонки: %s")
}

func Raceng(ctx context.Context, pilot string) winner {
	var totalTime time.Duration
	for {
		select {
		case <-ctx.Done():
			return winner{}
		default:
			for lap := 0; lap < 2; lap++ {
				waitTime := time.Duration(rand.Intn(100)+10) * time.Millisecond
				time.Sleep(waitTime)
				fmt.Printf("Lap: %d | time: %v", lap+1, waitTime)
				totalTime += waitTime
			}
			return winner{
				name:      pilot,
				totalTime: totalTime,
			}
		}
	}
}
