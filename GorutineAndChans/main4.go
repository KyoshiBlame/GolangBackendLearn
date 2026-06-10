package main

import "fmt"

func Createchh(n int) chan int {
	ch := make(chan int)
	go func() { // если просто написать ch <- n то функция остановиться и будет ждать пока из канала прочитают и ретурн не выпонися => программа уйдёт в дедлок
		ch <- n
	}()
	return ch
}

func Createchh2(n int) chan int {
	ch := make(chan int, 1) // в буфферизтрованном канале такой проблемы нету
	ch <- n
	return ch
}

func main() {
	fmt.Println("Start")
	fmt.Println(<-Createchh(12))
	fmt.Println(<-Createchh2(122))
	fmt.Println("end")
}
