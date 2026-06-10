package main

import (
	"fmt"
	"io"
	"os"
)

// короче как я понял дерьмо код )) теряет много памяти. Я сам догадался :)
func ReadWithDymamic(name string) ([]byte, error) {
	var data []byte
	buf := make([]byte, 1024)

	file, err := os.OpenFile(name, os.O_RDWR, 0600)
	if err != nil {
		panic(err)
	}
	for {
		cnt, err := file.Read(buf)
		if err != nil && err != io.EOF {
			panic(err)
		}

		data = append(data, buf[:cnt]...)

		if err == io.EOF {
			break
		}

		if cnt == len(buf) {
			buf = make([]byte, len(buf)*2)
		}
	}
	return data, nil
}

func main() {
	data, err := ReadWithDymamic("tekstFile")
	if err != nil {
		panic(err)
	}
	fmt.Println(string(data))
}
