package main

import (
	"fmt"
	"os"
)

// stdOut стандартный вывод, stdIn стандартный ввод
func main() {
	var (
		text  string
		text2 string
	)

	cnt, err := fmt.Scan(&text)
	if err != nil {
		panic(err)
	}
	fmt.Println(text, cnt)

	file, err := os.Open("tekstFile")
	if err != nil {
		panic(err)
	}
	defer func() {
		if err := file.Close(); err != nil {
			panic(err)
		}
	}()
	fmt.Fscan(file, &text2) //прекращает работу при переносе строки
	fmt.Println(text2)
}
