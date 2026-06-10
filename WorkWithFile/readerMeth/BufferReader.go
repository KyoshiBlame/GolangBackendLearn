package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
)

func BuffReader(name string) ([]byte, error) {
	var buff bytes.Buffer
	data := make([]byte, 100)

	file, err := os.OpenFile(name, os.O_RDWR, 0600)
	if err != nil {
		panic(err)
	}
	for {
		n, err := file.Read(data)
		switch {
		case n > 0:
			buff.Write(data[:n])
		case err != nil:
			if err == io.EOF {
				break
			}
			return nil, err
		}
	}
	return buff.Bytes(), nil
}

func main() {
	file, err := BuffReader("tekstFile")
	if err != nil {
		panic(err)
	}
	fmt.Println(file)
}
