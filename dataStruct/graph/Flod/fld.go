package main

import (
	"bufio"
	"fmt"
	"os"
)

const INF = int(1e18) // "бесконечность" - большое число

func floydWarshall(matrix [][]int, n, s, t int) int {
	// Корректируем индексы (вершины нумеруются с 1)
	s--
	t--

	// Создаем матрицу расстояний
	dist := make([][]int, n)
	for i := range dist {
		dist[i] = make([]int, n)
		copy(dist[i], matrix[i])

		// Заменяем -1 на INF и устанавливаем 0 на диагонали
		for j := range dist[i] {
			if i == j {
				dist[i][j] = 0
			} else if dist[i][j] == -1 {
				dist[i][j] = INF
			}
		}
	}

	// Алгоритм Флойда-Уоршелла
	for k := 0; k < n; k++ {
		for i := 0; i < n; i++ {
			if dist[i][k] == INF {
				continue
			}
			for j := 0; j < n; j++ {
				if dist[k][j] == INF {
					continue
				}
				if dist[i][k]+dist[k][j] < dist[i][j] {
					dist[i][j] = dist[i][k] + dist[k][j]
				}
			}
		}
	}

	// Возвращаем результат
	if dist[s][t] == INF || dist[s][t] < 0 {
		return -1
	}
	return dist[s][t]
}

func main() {
	var (
		in  = bufio.NewReader(os.Stdin)
		out = bufio.NewWriter(os.Stdout)
	)
	defer out.Flush()

	var n, s, t int
	fmt.Fscan(in, &n, &s, &t)

	// Читаем матрицу смежности
	matrix := make([][]int, n)
	for i := 0; i < n; i++ {
		matrix[i] = make([]int, n)
		for j := 0; j < n; j++ {
			fmt.Fscan(in, &matrix[i][j])
		}
	}

	// Находим кратчайшее расстояние
	result := floydWarshall(matrix, n, s, t)
	fmt.Fprintln(out, result)
}
