package main

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"sort"
	"sync"
	"time"
)

type RaceResult struct {
	Pilot     string
	TotalTime time.Duration
	LapTimes  []time.Duration
}

func main() {
	rand.Seed(time.Now().UnixNano())

	players := map[string]string{
		"Ferrari":  "Leclerc Charles",
		"Red Bull": "Max Verstappen",
		"Mclaren":  "Lando Norris",
		"Apx":      "Sonny Hayes",
	}

	var wg sync.WaitGroup
	results := make(chan RaceResult, len(players))
	var raceResults []RaceResult

	// Запускаем всех гонщиков
	for _, pilot := range players {
		wg.Add(1)
		go func(p string, RaceRes <-chan RaceResult) {
			defer wg.Done()
			Racing(pilot, results)
		}(pilot, results)
	}

	// Собираем результаты
	go func() {
		wg.Wait()
		close(results)
	}()

	// Обрабатываем результаты
	for result := range results {
		raceResults = append(raceResults, result)
	}

	// Сортируем по общему времени (от меньшего к большему)
	sort.Slice(raceResults, func(i, j int) bool {
		return raceResults[i].TotalTime < raceResults[j].TotalTime
	})

	var JsonSlice []interface{}

	for _, res := range raceResults {
		JsonSlice = append(JsonSlice, res)
	}
	u, _ := json.Marshal(JsonSlice)
	fmt.Println(u)

	var use2 interface{}

	json.Unmarshal(u, &use2)
	fmt.Println(use2)

}

func Racing(pilot string, RaceRes chan<- RaceResult) {
	var totalTime time.Duration
	lapTimes := make([]time.Duration, 3)

	for lap := 0; lap < 3; lap++ {
		lapTime := time.Duration(rand.Intn(1000)+500) * time.Millisecond
		lapTimes[lap] = lapTime
		totalTime += lapTime
		time.Sleep(lapTime) // Имитируем время прохождения круга
		fmt.Printf("%s завершил круг %d за %v\n", pilot, lap+1, lapTime)
	}

	RaceRes <- RaceResult{
		Pilot:     pilot,
		TotalTime: totalTime,
		LapTimes:  lapTimes,
	}
}
