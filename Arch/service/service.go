package main

import (
	"fmt"
	"io"
	"os"
	"strings"
)

func main() {
	data, _ := io.ReadAll(os.Stdin)

	var sb strings.Builder
	for _, ch := range data {
		if (ch >= 'a' && ch <= 'z') || (ch >= '0' && ch <= '9') {
			sb.WriteByte(ch)
		} else if ch >= 'A' && ch <= 'Z' {
			sb.WriteByte(ch + 32)
		} else if ch == ' ' || ch == '\n' || ch == '\r' || ch == '\t' {
			sb.WriteByte(' ')
		}
	}

	words := strings.Fields(sb.String())
	var filteredWords []string

	for _, word := range words {
		if len(word) > 3 {
			filteredWords = append(filteredWords, word)
		} else {

			var flag bool

			for _, v := range word {
				if v >= '0' && v <= '9' {
					flag = true
				}
			}

			if flag {
				filteredWords = append(filteredWords, word)
			}

		}
	}

	result := strings.Join(filteredWords, " ")
	fmt.Print(result)
}
