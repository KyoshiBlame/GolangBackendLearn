package main

import (
	"fmt"
	"io"
	"os"
)

func crtFile(name string, text string) {
	file, err := os.Create(name)
	if err != nil {
		panic(err)
	}
	file.WriteString(text)
	file.Close()
}

func opnFile(name string) ([]byte, int) {
	res := make([]byte, 185)

	file, err := os.Open(name)
	if err != nil {
		panic(err)
	}
	cnt, err := file.Read(res)
	if err != nil && err != io.EOF { //EOF важная проверка, чтобы убедиться, что файл полностью прочитан.
		panic(err)
	}
	defer func() {
		err := file.Close()
		if err != nil {
			panic(err)
		}
	}()
	return res, cnt //res - слайс байт, а cnt кол-во байт, которые прочёл reader.
}

func main() {
	//crtFile("tekstFile", "И вот опять,\nВ свой смертный час, осознаю:\nВ мире грез\nНе оставляю после себя\nНичего, кроме пустой пыли.")
	res, cnt := opnFileWithFlags("tekstFile")
	fmt.Println(string(res), cnt)
}

func opnFileWithFlags(name string) ([]byte, int) {
	res := make([]byte, 185)

	file, err := os.OpenFile(name, os.O_RDWR, 0600) //имя, флаг, права доступа
	if err != nil {
		panic(err)
	}
	file.WriteString("\nдобавленная строка")
	cnt, err := file.Read(res)
	if err != nil && err != io.EOF { //EOF важная проверка, чтобы убедиться, что файл полностью прочитан.
		panic(err)
	}
	defer func() {
		err := file.Close()
		if err != nil {
			panic(err)
		}
	}()
	return res, cnt //res - слайс байт, а cnt кол-во байт, которые прочёл reader.
}
