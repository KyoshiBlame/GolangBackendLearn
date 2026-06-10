package main

import "fmt"

type test struct {
	score     int
	dirtyTime int
	id        int
}

func qqSort(tests []test) []test {
	if len(tests) < 2 {
		return tests
	}

	var low, quel, high []test
	pilot := tests[0]

	for _, tt := range tests {
		switch {
		case tt.score > pilot.score:
			high = append(high, tt)
		case tt.score < pilot.score:
			low = append(low, tt)
		default:
			if tt.dirtyTime > pilot.dirtyTime {
				low = append(low, tt)
			} else if tt.dirtyTime < pilot.dirtyTime {
				high = append(high, tt)
			} else {
				if tt.id > pilot.id {
					low = append(low, tt)
				} else if tt.id < pilot.id {
					high = append(high, tt)
				} else {
					quel = append(quel, tt)
				}
			}
		}
	}
	return append(append(qqSort(high), quel...), qqSort(low)...)
}

func main() {
	var cnt, score, time int
	fmt.Scan(&cnt)
	res := make([]test, 0, cnt)
	for i := 0; i < cnt; i++ {
		fmt.Scan(&score, &time)
		res = append(res, test{
			score:     score,
			dirtyTime: time,
			id:        i + 1,
		})
	}
	resSOrt := qqSort(res)
	for _, r := range resSOrt {
		fmt.Print(r.id, " ")
	}
}
