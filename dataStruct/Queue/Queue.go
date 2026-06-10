package main

import (
	"fmt"
	"io"
	"os"
	"strings"
)

type Persone struct {
	next *Persone
	prev *Persone
	val  string
}

type Queue struct {
	head *Persone
	tail *Persone
	size int
}

func main() {
	data, _ := io.ReadAll(os.Stdin)
	input := string(data)

	lines := strings.Split(strings.TrimSpace(input), "\n")

	if len(lines) == 0 {
		return
	}

	var m int
	fmt.Sscanf(lines[0], "%d", &m)

	que := CrtQueue()

	for i := 1; i <= m && i < len(lines); i++ {
		line := strings.TrimSpace(lines[i])
		if line == "" {
			continue
		}

		parts := strings.Fields(line)
		if len(parts) < 2 {
			continue
		}

		side := parts[0]
		color := parts[1]

		var addedNode *Persone
		if side == "1" {
			addedNode = que.addLt(color)
		} else {
			addedNode = que.addRt(color)
		}

		que.DelCheck(addedNode)
	}

	que.Display()
}

func (qu *Queue) DelCheck(start *Persone) {
	current := start

	if start.prev != nil && start.prev.prev != nil {
		current = start.prev.prev
	} else if start.prev != nil {
		current = start.prev
	}

	for current != nil && current.next != nil && current.next.next != nil {
		if current.val == current.next.val && current.next.val == current.next.next.val {

			toDelete := current

			for toDelete.prev != nil && toDelete.prev.val == toDelete.val {
				toDelete = toDelete.prev
			}

			for i := 0; i < 3; i++ {
				nextNode := toDelete.next

				if toDelete.prev != nil {
					toDelete.prev.next = toDelete.next
				} else {
					qu.head = toDelete.next
				}

				if toDelete.next != nil {
					toDelete.next.prev = toDelete.prev
				} else {
					qu.tail = toDelete.prev
				}

				toDelete = nextNode
				qu.size--
			}

			if current.prev != nil {
				current = current.prev
			} else {
				current = qu.head
			}

			if qu.size < 3 {
				break
			}

		} else {
			current = current.next
		}

		if current == nil || current.next == nil || current.next.next == nil {
			break
		}
	}
}

func CrtQueue() *Queue {
	return &Queue{nil, nil, 0}
}

func (qu *Queue) addLt(val string) *Persone {
	newPerson := &Persone{next: nil, prev: nil, val: val}

	if qu.size == 0 {
		qu.head = newPerson
		qu.tail = newPerson
	} else {
		newPerson.next = qu.head
		qu.head.prev = newPerson
		qu.head = newPerson
	}
	qu.size++
	return newPerson
}

func (qu *Queue) addRt(val string) *Persone {
	newPerson := &Persone{next: nil, prev: nil, val: val}

	if qu.size == 0 {
		qu.head = newPerson
		qu.tail = newPerson
	} else {
		newPerson.prev = qu.tail
		qu.tail.next = newPerson
		qu.tail = newPerson
	}
	qu.size++
	return newPerson
}

func (qu *Queue) Display() {
	if qu.size == 0 {
		fmt.Println("-1")
		return
	}

	src := qu.head
	for src != nil {
		fmt.Printf("%s ", src.val)
		src = src.next
	}
	fmt.Println()
}
