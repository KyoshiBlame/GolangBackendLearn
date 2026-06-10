package main

import (
	"fmt"
	"math/rand"
	"sort"
	"sync"
	"time"
)

type raceresults struct {
	name      string
	laptime   []time.Duration
	totaltime time.Duration
}

func main() {
	racers := []string{"Artem", "Ivan", "Nikita", "Rojer"}
	chanRes := make(chan raceresults, len(racers))
	wg := &sync.WaitGroup{}
	var raceRes []raceresults

	for _, pilot := range racers {
		wg.Add(1)
		go func(p string) {
			chanRes <- goncohka(p)
			defer wg.Done()
		}(pilot)
	}

	go func() {
		wg.Wait()
		close(chanRes)
	}()

	for x := range chanRes {
		raceRes = append(raceRes, x)
	}

	sort.Slice(raceRes, func(i, j int) bool {
		return raceRes[i].totaltime < raceRes[j].totaltime
	})

	for x, z := range raceRes {
		fmt.Printf("%s занял %d место\n", z.name, x+1)
		for y, t := range z.laptime {
			fmt.Println("Время кругов:")
			fmt.Printf("круг: %d | время: %v\n", y, t)
		}
		fmt.Printf("Общее время: %v\n", z.totaltime)
	}

}

func goncohka(pilot string) raceresults {
	var totTime time.Duration
	allLap := []time.Duration{}
	for x := 0; x <= 2; x++ {
		lapTime := time.Duration(rand.Intn(1000)+500) * time.Millisecond
		totTime += lapTime
		allLap = append(allLap, lapTime)
		time.Sleep(lapTime)
		fmt.Printf("%s завершил круг %d за %v\n", pilot, x+1, lapTime)
	}

	return raceresults{
		name:      pilot,
		laptime:   allLap,
		totaltime: totTime,
	}
}
