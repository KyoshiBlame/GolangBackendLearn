package main

import (
	"context"
	"log"
	"time"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	go wowo(ctx)
	time.Sleep(11 * time.Second)
}

func wowo(ctx context.Context) {
	newctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	log.Println("Work starting")

	for {
		select {
		case <-newctx.Done():
			log.Println("Work done")
			return
		default:
			log.Println("Working...")
			time.Sleep(1 * time.Second)
		}
	}
}
