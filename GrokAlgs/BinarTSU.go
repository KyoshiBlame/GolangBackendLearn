package main

import "fmt"

func core(a, b, c, d, x float64) float64 {
	return a*x*x*x + b*x*x + c*x + d
}

func main() {
	var (
		a, b, c, d float64
	)

	l, r := -1000.0, 10000.0

	fmt.Scan(&a, &b, &c, &d)

	for (r - l) > 1e-10 { //0.0000000001 = 1e-10 чтобы интервал между ними был минимален
		mid := (r + l) / 2
		fmid := core(a, b, c, d, mid)
		if fmid == 0 {
			fmt.Printf("%.6f", mid)
			return
		}

		if a > 0 {
			if fmid > 0 {
				r = mid
			} else {
				l = mid
			}
		} else {
			if fmid > 0 {
				l = mid
			} else {
				r = mid
			}
		}
	}
	res := (l + r) / 2
	fmt.Printf("%.6f", res)
}
