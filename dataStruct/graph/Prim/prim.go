package main

import (
	"bufio"
	"fmt"
	"os"
)

const INF = 1 << 30

func prim(matrix [][]int, n int) (int, [][]int) {
	// Массив для хранения минимального расстояния до дерева
	minEdge := make([]int, n)
	// Массив для хранения предков (из какой вершины пришли)
	parent := make([]int, n)
	// Массив посещенных вершин
	visited := make([]bool, n)

	// Инициализация
	for i := 0; i < n; i++ {
		minEdge[i] = INF
		parent[i] = -1
	}

	// Начинаем с вершины 0
	minEdge[0] = 0
	totalWeight := 0

	// Строим MST из n вершин
	for i := 0; i < n; i++ {
		// Находим вершину с минимальным minEdge среди непосещенных
		v := -1
		for j := 0; j < n; j++ {
			if !visited[j] && (v == -1 || minEdge[j] < minEdge[v]) {
				v = j
			}
		}

		// Если не нашли подходящую вершину (граф несвязный)
		if minEdge[v] == INF {
			return totalWeight, nil
		}

		// Добавляем вершину в дерево
		visited[v] = true
		if parent[v] != -1 {
			totalWeight += minEdge[v]
		}

		// Обновляем minEdge для соседей
		for to := 0; to < n; to++ {
			if matrix[v][to] > 0 && !visited[to] && matrix[v][to] < minEdge[to] {
				minEdge[to] = matrix[v][to]
				parent[to] = v
			}
		}
	}

	// Строим матрицу смежности для MST
	mstMatrix := make([][]int, n)
	for i := 0; i < n; i++ {
		mstMatrix[i] = make([]int, n)
	}

	// Заполняем матрицу MST
	for i := 1; i < n; i++ {
		if parent[i] != -1 {
			mstMatrix[i][parent[i]] = minEdge[i]
			mstMatrix[parent[i]][i] = minEdge[i]
		}
	}

	return totalWeight, mstMatrix
}

func main() {
	var (
		in  = bufio.NewReader(os.Stdin)
		out = bufio.NewWriter(os.Stdout)
	)
	defer out.Flush()

	var n int
	fmt.Fscan(in, &n)

	// Читаем матрицу смежности
	matrix := make([][]int, n)
	for i := 0; i < n; i++ {
		matrix[i] = make([]int, n)
		for j := 0; j < n; j++ {
			fmt.Fscan(in, &matrix[i][j])
		}
	}

	// Находим MST
	totalWeight, mstMatrix := prim(matrix, n)

	// Выводим суммарный вес
	fmt.Fprintln(out, totalWeight)

	// Выводим матрицу смежности MST
	for i := 0; i < n; i++ {
		for j := 0; j < n; j++ {
			if j > 0 {
				fmt.Fprint(out, " ")
			}
			fmt.Fprint(out, mstMatrix[i][j])
		}
		fmt.Fprintln(out)
	}
}
