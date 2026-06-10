package main

import (
	"bufio"
	"fmt"
	"os"
)

func DFS(matx [][]int, v int, visits []int) {
	visits[v] = 1

	for i := 0; i < len(matx[v]); i++ {
		if visits[i] == 0 && matx[v][i] == 1 {
			DFS(matx, i, visits)
		}
	}
}

func main() {
	var (
		in     = bufio.NewReader(os.Stdin)
		out    = bufio.NewWriter(os.Stdout)
		cnt    int
		vertex int
	)
	defer out.Flush()

	fmt.Fscan(in, &cnt, &vertex)
	res := make([]int, cnt)

	matrix := make([][]int, 0, cnt)
	for i := 0; i < cnt; i++ {
		sl := make([]int, cnt)
		for j := 0; j < cnt; j++ {
			fmt.Fscan(in, &sl[j])
		}
		matrix = append(matrix, sl)
	}

	DFS(matrix, vertex-1, res)
	for i := range res {
		if res[i] == 1 {
			fmt.Fprintf(out, "%d ", i+1)
		}
	}
}
