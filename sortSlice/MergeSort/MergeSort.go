package main

import "fmt"

func Merge(left, right []int) []int {
	res := make([]int, 0, len(right)+len(left))
	i, j := 0, 0
	for i < len(left) && j < len(right) {
		if left[i] <= right[j] {
			res = append(res, left[i])
			i++
		} else {
			res = append(res, right[j])
			j++
		}
	}
	res = append(res, left[i:]...)
	res = append(res, right[j:]...)
	return res
}

func MergeSortRec(arr []int) []int {
	if len(arr) <= 1 {
		return arr
	}

	mid := len(arr) / 2
	left := MergeSortRec(arr[:mid])
	right := MergeSortRec(arr[mid:])
	merged := Merge(left, right)
	return merged
}

func main() {
	var cnt, n int
	fmt.Scan(&cnt)
	sl := make([]int, cnt)
	for i := 0; i < cnt; i++ {
		fmt.Scan(&n)
		sl[i] = n
	}
	for _, val := range MergeSortRec(sl) {
		fmt.Print(val, " ")
	}
}
