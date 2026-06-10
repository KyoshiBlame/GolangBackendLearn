package main

type Node struct {
	val   int
	right *Node
	left  *Node
}

type Tree struct {
	root *Node
	size int
}

func (t *Tree) CrtTree() *Tree {
	return &Tree{root: nil, size: 0}
}

func (t *Tree) AddLeft(val int) {

	NewNode := &Node{val: val}

	if t.size == 0 {
		t.root = NewNode
		return
	}

	var parent *Node
	current := t.root

	for current != nil {
		parent = current
		if val < current.val {
			current = current.left
		} else {
			current = current.right
		}
	}

	if parent.val < val {
		parent.right = NewNode
	} else {
		parent.left = NewNode
	}

}

func (t *Tree) AddRight(val int) {

	NewNode := &Node{val: val}

	if t.size == 0 {
		t.root = NewNode
	}

	t.root.right = NewNode
}

func main() {

}
