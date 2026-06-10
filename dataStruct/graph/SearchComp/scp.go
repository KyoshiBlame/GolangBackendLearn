package main

import (
	"bufio"
	"fmt"
	"os"
)

func DFS(matx [][]int, v int, visited []bool, component *[]int) {
	visited[v] = true
	*component = append(*component, v)

	for i := 0; i < len(matx); i++ {
		if !visited[i] && matx[v][i] == 1 {
			DFS(matx, i, visited, component)
		}
	}
}

func main() {
	var (
		in  = bufio.NewReader(os.Stdin)
		out = bufio.NewWriter(os.Stdout)
		cnt int
	)
	defer out.Flush()

	fmt.Fscan(in, &cnt)

	matrix := make([][]int, cnt)
	for i := 0; i < cnt; i++ {
		matrix[i] = make([]int, cnt)
		for j := 0; j < cnt; j++ {
			fmt.Fscan(in, &matrix[i][j])
		}
	}

	visited := make([]bool, cnt)
	components := [][]int{}

	for i := 0; i < cnt; i++ {
		if !visited[i] {
			component := []int{}
			DFS(matrix, i, visited, &component)
			components = append(components, component)
		}
	}

	fmt.Fprintln(out, len(components))

	for _, component := range components {
		fmt.Fprint(out, len(component))

		for _, v := range component {
			fmt.Fprint(out, " ", v+1)
		}
		fmt.Fprintln(out)
	}
}
