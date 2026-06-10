package main

import (
	"fmt"
	"io"
	"os"
	"strings"
)

type stack struct {
	prev *stack
	smb  string
}

type lstStack struct {
	tail *stack
	size int
}

func main() {

	data, _ := io.ReadAll(os.Stdin)
	line := strings.TrimSpace(string(data))

	lst := lstStack{}

	scobchickFromString(&lst, line)

}

func scobchickFromString(lst *lstStack, str string) {
	for _, char := range str {
		symbol := string(char)
		if symbol == "(" || symbol == "{" || symbol == "[" || symbol == "<" {
			lst.push(symbol)
		} else if symbol == ")" || symbol == "}" || symbol == "]" || symbol == ">" {
			if lst.size == 0 {
				fmt.Println(0)
				return
			}

			val := lst.pop()

			if !isMatch(val, symbol) {
				fmt.Println(0)
				return
			}
		}
	}

	if lst.size == 0 {
		fmt.Println(1)
	} else {
		fmt.Println(0)
	}
}

func isMatch(open, close string) bool {
	switch open {
	case "(":
		return close == ")"
	case "[":
		return close == "]"
	case "{":
		return close == "}"
	case "<":
		return close == ">"
	default:
		return false
	}
}

func (st *lstStack) pop() string {

	if st.size == 0 {
		return ""
	}

	val := st.tail.smb
	st.tail = st.tail.prev
	st.size--
	return val
}

func (st *lstStack) push(r string) {

	Newstack := &stack{smb: r, prev: nil}

	if st.size == 0 {
		st.tail = Newstack
		st.size++
		return
	}

	Newstack.prev = st.tail
	st.tail = Newstack
	st.size++

}

func (st *lstStack) peak() {

	if st.size == 0 {
		fmt.Errorf("stack if empty")
		return
	}

	current := st.tail

	for current != nil {
		fmt.Printf("%s ", current.smb)
		current = current.prev
	}

	fmt.Println()
}
