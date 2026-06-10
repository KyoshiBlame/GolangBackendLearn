package main

import (
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

type Pipeline struct {
	Filter    func(int) bool
	Transform func(int) int
}

func parseInput(input string) ([]int, error) {
	return parseNumbers(strings.Split(strings.TrimSpace(input), ","))
}

func parseNumbers(parts []string) ([]int, error) {
	if len(parts) == 0 {
		return []int{}, nil
	}

	value, err := strconv.Atoi(strings.TrimSpace(parts[0]))
	if err != nil {
		return nil, err
	}

	tail, err := parseNumbers(parts[1:])
	if err != nil {
		return nil, err
	}

	return append([]int{value}, tail...), nil
}

func filterInts(values []int, predicate func(int) bool) []int {
	if len(values) == 0 {
		return []int{}
	}

	tail := filterInts(values[1:], predicate)
	if predicate(values[0]) {
		return append([]int{values[0]}, tail...)
	}

	return tail
}

func mapInts(values []int, mapper func(int) int) []int {
	if len(values) == 0 {
		return []int{}
	}

	return append([]int{mapper(values[0])}, mapInts(values[1:], mapper)...)
}

func formatInts(values []int) string {
	if len(values) == 0 {
		return ""
	}

	if len(values) == 1 {
		return strconv.Itoa(values[0])
	}

	return strconv.Itoa(values[0]) + ", " + formatInts(values[1:])
}

func main() {
	raw, err := io.ReadAll(os.Stdin)
	if err != nil {
		fmt.Println("Read error:", err)
		return
	}

	numbers, err := parseInput(string(raw))
	if err != nil {
		fmt.Println("Parse error:", err)
		return
	}

	pipeline := Pipeline{
		Filter: func(x int) bool { return x > 0 && x%3 == 0 && x%5 != 0 },
		Transform: func(x int) int {
			return x * x
		},
	}

	// Filter: func(x int) bool { return x > 0 }
	// Filter: func(x int) bool { return x%3 == 0 }
	// Filter: func(x int) bool { return x%5 != 0 }

	// Transform: func(x int) int { return x * x }
	// Transform: func(x int) int { return x + 7 }
	// Transform: func(x int) int { return x * 3 }

	filtered := filterInts(numbers, pipeline.Filter)
	transformed := mapInts(filtered, pipeline.Transform)

	fmt.Println(formatInts(numbers))
	fmt.Println(formatInts(filtered))
	fmt.Println(formatInts(transformed))
}
