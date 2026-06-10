package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type monetka struct {
	name   string
	chance float64
}

func main() {
	var (
		bag      []monetka
		k, count int
		reader   = bufio.NewReader(os.Stdin)
	)

	fmt.Scan(&k, &count)

	for i := 0; i < count; i++ {
		line, _ := reader.ReadString('\n')
		data := strings.Split(line, " ")

	}
}
