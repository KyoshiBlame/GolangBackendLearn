package main

import (
	"fmt"
	"io"
	"os"
)

func main() {
	data, _ := io.ReadAll(os.Stdin)

	res := make([]byte, 0)

	for _, ch := range data {
		if ch >= '0' && ch <= '9' {
			res = append(res, ch)
		} else if ch >= 'a' && ch <= 'z' {
			res = append(res, ch)
		} else if ch >= 'A' && ch <= 'Z' {
			res = append(res, ch+32)
		} else if ch == ' ' || ch == '\n' {
			res = append(res, ch)
		}
	}

	fmt.Print(string(res))
}
