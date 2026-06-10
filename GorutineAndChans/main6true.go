package main

import (
	"fmt"
)

// Генератор: отправляет числа 1-10 в канал
func generate(out chan<- int) {
	for i := 1; i <= 10; i++ {
		out <- i
	}
	close(out) // Закрываем канал после отправки всех чисел
}

// Фильтр чётных: читает из in, отправляет чётные в out
func filterEven(in <-chan int, out chan<- int) {
	for num := range in { // Читает, пока канал не закрыт
		if num%2 == 0 {
			out <- num
		}
	}
	close(out) // Закрываем канал после обработки
}

// Квадратор: читает числа из in и печатает их квадраты
func square(in <-chan int) {
	for num := range in {
		fmt.Println(num * num)
	}
}

func main() {
	chNumbers := make(chan int) // Канал для генератора
	chEven := make(chan int)    // Канал для чётных чисел

	// Запускаем конвейер
	go generate(chNumbers)
	go filterEven(chNumbers, chEven)
	square(chEven) // Можно тоже запустить как горутину, но тогда нужен WaitGroup
}
