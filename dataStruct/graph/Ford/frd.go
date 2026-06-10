package main

import (
	"bufio"
	"fmt"
	"os"
)

const INF = int(1e9)

type Edge struct {
	from   int
	to     int
	weight int
}

func bellmanFord(edges []Edge, n, m, start int) []string {
	dist := make([]int, n)
	for i := range dist {
		dist[i] = INF
	}
	dist[start-1] = 0

	for i := 0; i < n-1; i++ {
		changed := false
		for j := 0; j < m; j++ {
			e := edges[j]
			from, to, weight := e.from-1, e.to-1, e.weight

			if dist[from] < INF {
				newDist := dist[from] + weight
				if newDist < dist[to] {
					dist[to] = newDist
					changed = true
				}
			}
		}
		if !changed {
			break
		}
	}

	result := make([]string, n)
	for i := 0; i < n; i++ {
		if dist[i] == INF {
			result[i] = "No"
		} else {
			result[i] = fmt.Sprintf("%d", dist[i])
		}
	}

	return result
}

func main() {
	var (
		in  = bufio.NewReader(os.Stdin)
		out = bufio.NewWriter(os.Stdout)
	)
	defer out.Flush()

	var n, m int
	fmt.Fscan(in, &n, &m)

	edges := make([]Edge, m)
	for i := 0; i < m; i++ {
		var from, to, weight int
		fmt.Fscan(in, &from, &to, &weight)
		edges[i] = Edge{from: from, to: to, weight: weight}
	}

	result := bellmanFord(edges, n, m, 1)

	for i := 0; i < n; i++ {
		if i > 0 {
			fmt.Fprint(out, " ")
		}
		fmt.Fprint(out, result[i])
	}
	fmt.Fprintln(out)
}
