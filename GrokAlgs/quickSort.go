package main

import (
	"fmt"
	"math/rand/v2"
)

func QuickSort(sl []int) []int {
	if len(sl) < 2 {
		return sl
	}
	var (
		low, hight, quak []int
	)
	pilot := sl[rand.IntN(len(sl))]
	for _, item := range sl {
		switch {
		case item > pilot:
			hight = append(hight, item)
		case item < pilot:
			low = append(low, item)
		default:
			quak = append(quak, item)
		}
	}
	return append(append(QuickSort(low), quak...), QuickSort(hight)...)
}

func main() {
	sl := []int{1, 24, 214, 1, 51, 2, 65, 5, 35, 414, 155235}
	fmt.Println("Slice befor: ", sl)
	sortedsl := QuickSort(sl)
	fmt.Println("Slice after: ", sortedsl)
}
