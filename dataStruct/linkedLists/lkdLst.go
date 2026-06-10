package main

import (
	"fmt"
	"io"
	"os"
	"strings"
)

type ListNode struct {
	value string
	next  *ListNode
	prev  *ListNode
}

type linkedList struct {
	head *ListNode
	tail *ListNode
	size int
}

func newLinkedLst() *linkedList {
	return &linkedList{head: nil, size: 0, tail: nil}
}

func (ll *linkedList) addStart(val string) {
	newNode := ListNode{val, nil, nil}
	if ll.size == 0 {
		ll.head = &newNode
		ll.tail = &newNode
	} else {
		newNode.next = ll.head
		ll.head.prev = &newNode
		ll.head = &newNode
	}
	ll.size++
}

func (ll *linkedList) addEnd(val string) {
	newNode := ListNode{val, nil, nil}
	if ll.size == 0 {
		ll.head = &newNode
		ll.tail = &newNode
	} else {
		newNode.prev = ll.tail
		ll.tail.next = &newNode
		ll.tail = &newNode
	}
	ll.size++
}

func (ll *linkedList) Display() {
	corrent := ll.head
	for corrent != nil {
		fmt.Printf("%s ", corrent.value)
		corrent = corrent.next
	}
	fmt.Println()
}

func (ll *linkedList) addChoose(val string, pos int) {
	if pos < 1 || pos > ll.size+1 {
		return
	}

	if pos == 1 {
		ll.addStart(val)
		return
	} else if pos > ll.size {
		ll.addEnd(val)
		return
	}

	current := ll.head
	for i := 1; i < pos-1; i++ {
		current = current.next
	}

	newNode := &ListNode{
		value: val,
		next:  current.next,
		prev:  current,
	}

	current.next.prev = newNode
	current.next = newNode
	ll.size++
}

func main() {
	data, _ := io.ReadAll(os.Stdin)
	line := string(data)

	words := strings.Fields(line)
	lst := newLinkedLst()

	for i := 0; i < len(words); i++ {
		lst.addEnd(words[i])
	}

	lst.Display()

}

func (ll *linkedList) SwapNodes(a, b string) {
	if ll.size < 2 || a == b {
		return
	}

	var NodeA, NodeB *ListNode

	current := ll.head
	for current != nil {
		if current.value == a {
			NodeA = current
		}
		if current.value == b {
			NodeB = current
		}
		if NodeA != nil && NodeB != nil {
			break
		}
		current = current.next
	}

	if NodeA == nil || NodeB == nil {
		return
	}

	if NodeA.next == NodeB {

		ll.swapAdjacent(NodeA, NodeB)
		return
	} else if NodeB.next == NodeA {

		ll.swapAdjacent(NodeB, NodeA)
		return
	}

	Aprev, Anext := NodeA.prev, NodeA.next
	Bprev, Bnext := NodeB.prev, NodeB.next

	if Aprev != nil {
		Aprev.next = NodeB
	} else {
		ll.head = NodeB
	}
	if Anext != nil {
		Anext.prev = NodeB
	} else {
		ll.tail = NodeB
	}

	if Bprev != nil {
		Bprev.next = NodeA
	} else {
		ll.head = NodeA
	}
	if Bnext != nil {
		Bnext.prev = NodeA
	} else {
		ll.tail = NodeA
	}

	NodeA.prev, NodeA.next = Bprev, Bnext
	NodeB.prev, NodeB.next = Aprev, Anext
}

func (ll *linkedList) swapAdjacent(first, second *ListNode) {

	prevNode := first.prev
	nextNode := second.next

	if prevNode != nil {
		prevNode.next = second
	} else {
		ll.head = second
	}

	if nextNode != nil {
		nextNode.prev = first
	} else {
		ll.tail = first
	}

	second.prev = prevNode
	second.next = first
	first.prev = second
	first.next = nextNode
}

func (ll *linkedList) LkdDelete(val string) {

	if ll.size == 0 {
		fmt.Println("list is empty")
		return
	}

	if ll.size == 1 {
		ll.head = nil
		ll.tail = nil
		ll.size--
		return
	}

	if ll.head.value == val {
		ll.head.next.prev = nil
		ll.head = ll.head.next
		ll.size--
		return
	} else if ll.tail.value == val {
		ll.tail.prev.next = nil
		ll.tail = ll.tail.prev
		ll.size--
		return
	}

	current := ll.head
	for current != nil {
		if current.value == val {
			break
		}
		current = current.next
	}

	current.prev.next = current.next
	current.next.prev = current.prev
	ll.size--
}

func (ll *linkedList) DisplayDetailed() {
	current := ll.head
	fmt.Println("Детальная информация:")

	// Показываем head и tail
	headVal := "nil"
	if ll.head != nil {
		headVal = fmt.Sprintf("%v", ll.head.value)
	}
	tailVal := "nil"
	if ll.tail != nil {
		tailVal = fmt.Sprintf("%v", ll.tail.value)
	}
	fmt.Printf("HEAD: %v, TAIL: %v, SIZE: %v\n", headVal, tailVal, ll.size)
	fmt.Println("--- Элементы списка ---")

	for current != nil {
		prevVal := "nil"
		if current.prev != nil {
			prevVal = fmt.Sprintf("%v", current.prev.value)
		}
		nextVal := "nil"
		if current.next != nil {
			nextVal = fmt.Sprintf("%v", current.next.value)
		}

		// Помечаем head и tail в выводе
		marker := ""
		if current == ll.head && current == ll.tail {
			marker = " (HEAD & TAIL)"
		} else if current == ll.head {
			marker = " (HEAD)"
		} else if current == ll.tail {
			marker = " (TAIL)"
		}

		fmt.Printf("Value: %v, Prev: %v, Next: %s%s\n",
			current.value, prevVal, nextVal, marker)
		current = current.next
	}
	fmt.Println("--- Конец списка ---")
}
