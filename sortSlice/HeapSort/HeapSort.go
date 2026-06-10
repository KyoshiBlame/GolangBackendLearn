package main

import "fmt"

func heapify(arr []int, n, i int) {

	lerg := i
	left := 2*i + 1
	right := 2*i + 2

	if left < n && arr[i] < arr[left] {
		lerg = left
	}

	if right < n && arr[lerg] < arr[right] {
		lerg = right
	}

	if lerg != i {
		arr[i], arr[lerg] = arr[lerg], arr[i]
		heapify(arr, n, lerg)
	}
}

func heapSort(arr []int) {
	n := len(arr)

	for i := n; i >= 0; i-- {
		heapify(arr, n, i)
	}

	for i := n - 1; i >= 0; i-- {
		arr[i], arr[0] = arr[0], arr[i]
		heapify(arr, i, 0)
	}
}

func main() {

	var cnt, n int

	fmt.Scan(&cnt)
	sl := make([]int, cnt)

	for i := 0; i < cnt; i++ {
		fmt.Scan(&n)
		sl[i] = n
	}

	heapSort(sl)

	fmt.Println(sl)

}
