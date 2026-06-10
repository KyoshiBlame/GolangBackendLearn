package main

import (
	"bufio"
	"fmt"
	"os"
)

type Node struct {
	next *Node
	val  int
}

type Queue struct {
	head *Node
	tail *Node
	size int
}

func (q *Queue) push(val int) {
	newNode := &Node{val: val, next: nil}
	if q.size == 0 {
		q.head = newNode
		q.tail = newNode
	} else {
		q.tail.next = newNode
		q.tail = newNode
	}
	q.size++
}

func (q *Queue) pop() int {
	if q.size == 0 {
		panic("error: Queue is empty")
	}
	vertex := q.head.val
	q.head = q.head.next
	if q.head == nil {
		q.tail = nil
	}
	q.size--
	return vertex
}

func (q *Queue) empty() bool {
	return q.size == 0
}

func createQueue() *Queue {
	return &Queue{}
}

func GetPath(from []int, finish, start int) []int {
	if from[finish] == -1 && finish != start {
		return []int{}
	}

	path := []int{}
	for i := finish; i != -1; i = from[i] {
		path = append(path, i)
	}

	for i, j := 0, len(path)-1; i < j; i, j = i+1, j-1 {
		path[i], path[j] = path[j], path[i]
	}

	return path
}

func BFSMatrix(mat [][]int, start int) ([]int, []int) {
	n := len(mat)

	visited := make([]bool, n)
	from := make([]int, n)
	for i := range from {
		from[i] = -1
	}

	const INF = -1
	dist := make([]int, n)
	for i := range dist {
		dist[i] = INF
	}

	queue := createQueue()

	visited[start] = true
	dist[start] = 0
	queue.push(start)

	for !queue.empty() {
		v := queue.pop()

		for i := 0; i < n; i++ {
			if mat[v][i] == 1 && !visited[i] {
				visited[i] = true
				dist[i] = dist[v] + 1
				from[i] = v
				queue.push(i)
			}
		}
	}

	return dist, from
}

func main() {
	var (
		cnt int
		in  = bufio.NewReader(os.Stdin)
		out = bufio.NewWriter(os.Stdout)
	)
	defer out.Flush()

	fmt.Fscan(in, &cnt)
	matx := make([][]int, cnt)
	for i := 0; i < cnt; i++ {
		matx[i] = make([]int, cnt)
		for j := 0; j < cnt; j++ {
			fmt.Fscan(in, &matx[i][j])
		}
	}

	var start, finish int
	fmt.Fscan(in, &start, &finish)

	start--
	finish--

	dist, from := BFSMatrix(matx, start)
	path := GetPath(from, finish, start)

	if len(path) == 0 {

		fmt.Fprintln(out, -1)
	} else {

		fmt.Fprintln(out, dist[finish])

		if dist[finish] > 0 {
			for i, v := range path {
				if i > 0 {
					fmt.Fprint(out, " ")
				}
				fmt.Fprint(out, v+1)
			}
			fmt.Fprintln(out)
		}
	}
}
