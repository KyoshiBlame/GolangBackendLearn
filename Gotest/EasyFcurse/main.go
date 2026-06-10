package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
)

func wweqqq(input io.Reader, output io.Writer) error {
	in := bufio.NewScanner(input)
	var prev string
	for in.Scan() {
		txt := in.Text()
		if txt == prev {
			continue
		}
		if txt < prev {
			return fmt.Errorf("invalid input")
		}
		prev = txt
		fmt.Fprintln(output, txt)
	}
	return nil
}

func main() {
	err := wweqqq(os.Stdin, os.Stdout)
	if err != nil {
		panic(err.Error())
	}
}
