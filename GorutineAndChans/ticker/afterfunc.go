package main

import (
	"fmt"
	"time"
)

func SayMyName() {
	fmt.Println("Hello, Nikita!😀")
}

func main() {
	timer := time.AfterFunc(1*time.Second, SayMyName) // Функция вызывается через скунду, если main кончится раньше, то фунция не вызовиться.

	fmt.Scanln()
	timer.Stop()
	fmt.Scanln()
}
