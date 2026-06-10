package main

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"time"
)

type resp struct {
	id  int
	err error
}

func main() {
	rand.Seed(time.Now().Unix())
	ctx := context.Background()
	ctx, _ = context.WithTimeout(ctx, time.Second*3)

	channel := make(chan resp)

	go RcpRout(ctx, channel)

	defer close(channel)

	res := <-channel
	fmt.Println(res.id, res.err)
}

func RcpRout(ctx context.Context, ch chan<- resp) {
	select {
	case <-ctx.Done():
		ch <- resp{
			id:  1,
			err: errors.New("TimeOut"),
		}
	case <-time.After(time.Second * 2):
		ch <- resp{
			id:  0,
			err: errors.New("Time after"),
		}
	}
}
