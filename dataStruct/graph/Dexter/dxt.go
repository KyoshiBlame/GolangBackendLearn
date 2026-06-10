package main

import (
	"bufio"
	"fmt"
	"os"
)

const INF = int(1e9) // "бесконечность"

// Алгоритм Дейкстры для нахождения кратчайшего пути от start до finish
func dijkstra(matrix [][]int, start, finish, n int) int {
	// Корректируем индексы (вершины нумеруются с 1)
	start--
	finish--

	// Массив минимальных расстояний
	dist := make([]int, n)
	for i := range dist {
		dist[i] = INF
	}
	dist[start] = 0

	// Массив посещенных вершин
	visited := make([]bool, n)

	for i := 0; i < n; i++ {
		// Находим вершину с минимальным расстоянием, еще не посещенную
		v := -1
		for j := 0; j < n; j++ {
			if !visited[j] && (v == -1 || dist[j] < dist[v]) {
				v = j
			}
		}

		// Если не нашли подходящую вершину или расстояние до нее INF, выходим
		if v == -1 || dist[v] == INF {
			break
		}

		// Помечаем вершину как посещенную
		visited[v] = true

		// Обновляем расстояния до соседей
		for u := 0; u < n; u++ {
			// Если есть ребро от v к u (вес >= 0)
			if matrix[v][u] >= 0 {
				newDist := dist[v] + matrix[v][u]
				if newDist < dist[u] {
					dist[u] = newDist
				}
			}
		}
	}

	// Возвращаем результат
	if dist[finish] == INF {
		return -1
	}
	return dist[finish]
}

func main() {
	var (
		in  = bufio.NewReader(os.Stdin)
		out = bufio.NewWriter(os.Stdout)
	)
	defer out.Flush()

	var n, s, f int
	fmt.Fscan(in, &n, &s, &f)

	// Читаем матрицу смежности
	matrix := make([][]int, n)
	for i := 0; i < n; i++ {
		matrix[i] = make([]int, n)
		for j := 0; j < n; j++ {
			fmt.Fscan(in, &matrix[i][j])
		}
	}

	// Находим кратчайшее расстояние
	result := dijkstra(matrix, s, f, n)
	fmt.Fprintln(out, result)
}
