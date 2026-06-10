package main

import "fmt"

// в массиве берётся опорный элемент и весь массив делиться на больще него равно ему меньше его
func QuickSort(sl []int) []int {
	if len(sl) < 2 {
		return sl
	}
	var (
		low, hight, quak []int
	)
	pilot := sl[len(sl)/2]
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
	sl := []int{1, 3, 4, 1, 5, 1, 2}
	fmt.Println("Slice befor: ", sl)
	sortedsl := QuickSort(sl)
	fmt.Println("Slice after: ", sortedsl)
}
