package main

import (
	"fmt"
)

func double(num_ch chan int) {

	value := <-num_ch
	num_ch <- value + value
}

// вычисляем квадрат числа
func SSquare(num_ch chan int) {

	value := <-num_ch
	//time.Sleep(1 * time.Second)
	num_ch <- value * value
}

// вычисляем куб числа
func cube(num_ch chan int) {

	value := <-num_ch
	//time.Sleep(1 * time.Second)
	num_ch <- value * value * value
}

func main() {

	sqr_ch := make(chan int)
	cube_ch := make(chan int)
	double_ch := make(chan int)

	go SSquare(sqr_ch)
	go cube(cube_ch)
	go double(double_ch)

	sqr_ch <- 3
	cube_ch <- 5
	double_ch <- 7

	for i := 1; i <= 3; i++ { // обработка данных из за for без параметров select не останавливается на первом собитие, ав всё время ожидает все возможные.
		select {

		case sqr_val := <-sqr_ch:
			fmt.Println("Square:", sqr_val)

		case cube_val := <-cube_ch:
			fmt.Println("Cube:", cube_val)

		case double_val := <-double_ch:
			fmt.Println("Double:", double_val)

		default:
			fmt.Println("No chosen")
		}
	}
}
