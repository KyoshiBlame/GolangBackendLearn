package main

import (
	"bufio"
	"fmt"
	"os"
)

func findLeft(arr []int, target int) int {
	left, right := 0, len(arr)-1
	result := -1

	for left <= right {
		mid := left + (right-left)/2

		if arr[mid] == target {
			result = mid
			right = mid - 1
		} else if arr[mid] < target {
			left = mid + 1
		} else {
			right = mid - 1
		}
	}

	return result
}

func findRight(arr []int, target int) int {
	left, right := 0, len(arr)-1
	result := -1

	for left <= right {
		mid := left + (right-left)/2

		if arr[mid] == target {
			result = mid
			left = mid + 1
		} else if arr[mid] < target {
			left = mid + 1
		} else {
			right = mid - 1
		}
	}

	return result
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()
	var n int
	fmt.Fscan(in, &n)

	arr := make([]int, n)
	for i := 0; i < n; i++ {
		fmt.Fscan(in, &arr[i])
	}

	var m int
	fmt.Fscan(in, &m)

	for i := 0; i < m; i++ {
		var k int
		fmt.Fscan(in, &k)

		left := findLeft(arr, k)
		right := findRight(arr, k)

		if left == -1 {
			fmt.Fprintf(out, "Not found\n")
		} else {

			fmt.Fprintf(out, "%d %d\n", left+1, right+1)
		}
	}
}
