package main

import "fmt"

//pipline это порядок выполнения оперций 

func generate[T any](values ...T) <-chan T {
	outChan := make(chan T)

	go func() {
		defer close(outChan)
		for _, val := range values {
			outChan <- val
		}
	}()

	return outChan
}

func process[T any](inchan <-chan T, action func(T) T) <-chan T {
	outChan := make(chan T)

	go func() {
		defer close(outChan)
		for val := range inchan {
			outChan <- action(val)
		}
	}()
	return outChan
}

func main() {
	values := []int{1, 2, 3, 4, 5, 6, 7, 8, 91, 10}
	mul := func(val int) int {
		return val * val
	}

	for val := range process(generate(values...), mul) {
		fmt.Println(val)
	}
}
