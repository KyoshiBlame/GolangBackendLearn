package main

import (
	"fmt"
	"sort"
)

func Searching(sl map[string]string, goal string) (int, string) {
	name := make([]string, 0, len(sl))
	for i := range sl {
		name = append(name, i)
	}
	sort.Strings(name)

	var (
		low   = 0
		hight = len(name) - 1
	)

	for low <= hight {
		mid := (low + hight) / 2
		if name[mid] == goal {
			return mid, sl[goal]
		}
		if name[mid] > goal {
			hight = mid - 1
		} else {
			low = mid + 1
		}
	}
	return 0, ""
}

func main() {

	ss := map[string]string{
		"Artem":  "92312314",
		"Border": "9124124",
		"Cerfod": "3123415",
		"Dertod": "66245621",
		"Egor":   "32141",
		"Ftrod":  "124315",
	}

	pos, num := Searching(ss, "Dertod")
	fmt.Printf("Позиция: %d | Номер: %s", pos, num)
}
