package main

import (
	"fmt"
)

func Searchval(sl [7]int, num int) (int, error) {
	low := 0
	hight := len(sl) - 1

	for low <= hight {
		mid := (low + hight) / 2

		if sl[mid] == num {
			return mid, nil
		}
		if sl[mid] > num {
			hight = mid - 1
		} else {
			low = mid + 1
		}
	}
	return 0, nil
}

func main() {

	s := [7]int{1, 33, 44, 55, 12, 49, 21}

	index, err := Searchval(s, 44)
	if err != nil {
		fmt.Println(err)
	} else {
		fmt.Println("Found at index:", index+1)
	}
}
