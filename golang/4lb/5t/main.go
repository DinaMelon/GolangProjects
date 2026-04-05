package main

import (
	"fmt"
	"triangle/triangle"
)

func main() {
	// перем реализует интерфейс triangle.Triangle
	var triangleCalculator triangle.Triangle = &triangle.TriangleExample{ // используем структуру TriangleExample
		A: triangle.Point{X: 0, Y: 0}, //координаты вершин треугольника
		B: triangle.Point{X: 4, Y: 0},
		C: triangle.Point{X: 2, Y: 3},
	}

	fmt.Printf("Площадь: %f\n", triangleCalculator.GetArea())       //площадь
	fmt.Printf("Периметр: %f\n", triangleCalculator.GetPerimeter()) //периметр

	point1 := triangle.Point{X: 3, Y: 9} // Внутри
	if triangleCalculator.Contains(point1) {
		fmt.Printf("Точка находится внутри\n")
	} else {
		fmt.Printf("Точка находится снаружи\n")
	}

	point2 := triangle.Point{X: 3, Y: 6} // Снаружи
	if triangleCalculator.Contains(point2) {
		fmt.Printf("Точка находится внутри\n")
	} else {
		fmt.Printf("Точка находится снаружи\n")
	}
}
