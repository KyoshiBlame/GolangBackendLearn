package main

import "fmt"

func fib(n int) int {
	fl := make([]int, n+1)
	fl[0] = 0
	fl[1] = 1
	for i := 2; i <= n; i++ {
		fl[i] = fl[i-1] + fl[i-2]
	}
	return fl[n]
}
func main() {
	fmt.Println(fib(6))
}
