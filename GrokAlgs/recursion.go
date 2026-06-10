package main

import "fmt"

func Recurs(i int) {
	fmt.Println(i)
	if i == 0 {
		fmt.Println("Func stop")
	} else {
		Recurs(i - 1)
	}
}

func main() {
	Recurs(10)
}
