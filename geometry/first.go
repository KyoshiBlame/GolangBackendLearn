package main

import (
	"fmt"
	"math"
)

type Point struct {
	x, y float64
}

func createTriangle(side, angle1Deg, angle2Deg float64) (Point, Point, Point) {

	angle1Rad := angle1Deg * math.Pi / 180
	angle2Rad := angle2Deg * math.Pi / 180

	angle3Deg := 180 - angle1Deg - angle2Deg
	angle3Rad := angle3Deg * math.Pi / 180

	AC := side * math.Sin(angle2Rad) / math.Sin(angle3Rad)

	A := Point{x: 0, y: 0}

	B := Point{x: side, y: 0}

	C := Point{
		x: AC * math.Cos(angle1Rad),
		y: AC * math.Sin(angle1Rad),
	}

	return A, B, C
}

func main() {
	var side, angle1, angle2 float64
	fmt.Scan(&side, &angle1, &angle2)

	A, B, C := createTriangle(side, angle1, angle2)

	fmt.Printf("%.6f %.6f\n", A.x, A.y)
	fmt.Printf("%.6f %.6f\n", B.x, B.y)
	fmt.Printf("%.6f %.6f\n", C.x, C.y)
}
