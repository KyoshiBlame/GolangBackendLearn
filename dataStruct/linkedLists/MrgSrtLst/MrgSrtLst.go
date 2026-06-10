package main

import (
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

type ListNode struct {
	value int64
	next  *ListNode
}

type linkedList struct {
	head *ListNode
	size int
}

func newLinkedLst() *linkedList {
	return &linkedList{head: nil, size: 0}
}

func (ll *linkedList) addStart(val int64) {
	newNode := &ListNode{val, nil}
	if ll.size == 0 {
		ll.head = newNode
	} else {
		newNode.next = ll.head
		ll.head = newNode
	}
	ll.size++
}

func (ll *linkedList) addEnd(val int64) {
	newNode := &ListNode{val, nil}
	if ll.size == 0 {
		ll.head = newNode
		ll.size++
		return
	}

	current := ll.head
	for current.next != nil {
		current = current.next
	}

	current.next = newNode
	ll.size++
}

func (ll *linkedList) Display() {
	current := ll.head
	for current != nil {
		fmt.Printf("%d ", current.value)
		current = current.next
	}
	fmt.Println()
}

func (ll *linkedList) split(head *ListNode) *ListNode {
	if head == nil || head.next == nil {
		return nil
	}

	slow := head
	fast := head.next

	for fast != nil && fast.next != nil {
		slow = slow.next
		fast = fast.next.next
	}

	second := slow.next
	slow.next = nil
	return second
}

func (ll *linkedList) merge(first *ListNode, second *ListNode) *ListNode {
	if first == nil {
		return second
	}
	if second == nil {
		return first
	}

	if first.value < second.value {
		first.next = ll.merge(first.next, second)
		return first
	} else {
		second.next = ll.merge(first, second.next)
		return second
	}
}

func (ll *linkedList) mergeSort(head *ListNode) *ListNode {
	if head == nil || head.next == nil {
		return head
	}

	second := ll.split(head)
	left := ll.mergeSort(head)
	right := ll.mergeSort(second)

	return ll.merge(left, right)
}

func (ll *linkedList) Sort() {
	ll.head = ll.mergeSort(ll.head)
}

func main() {
	data, _ := io.ReadAll(os.Stdin)
	line := string(data)

	words := strings.Fields(line)
	lst := newLinkedLst()

	for i := 0; i < len(words); i++ {
		num, _ := strconv.ParseInt(words[i], 10, 64)
		lst.addEnd(num)
	}

	lst.Sort()
	lst.Display()
}
