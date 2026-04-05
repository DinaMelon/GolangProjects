package triangle

import (
	"math"
)

// у точки на плоскости 2 координаты x y
type Point struct {
	X float64
	Y float64
}

// любая структура реализующая эти методы может считаться треугольником
type Triangle interface { // интерфейс который описывает поведение треугольника
	GetArea() float64
	GetPerimeter() float64
	Contains(point Point) bool // проверяем находится ли точка внутри треугольника
}

type TriangleExample struct { //храним треугольник с тремя вершнами
	A Point
	B Point
	C Point
}

func areaOfTriangle(p1 Point, p2 Point, p3 Point) float64 {
	return math.Abs((p1.X*(p2.Y-p3.Y) + p2.X*(p3.Y-p1.Y) + p3.X*(p1.Y-p2.Y)) / 2)
} //вычисляет площадь треугольника по координатам трёх точек

func (t *TriangleExample) GetArea() float64 {
	return areaOfTriangle(t.A, t.B, t.C)
}

// проверка на внутри точка или нет
func (t *TriangleExample) Contains(point Point) bool {
	area1 := areaOfTriangle(point, t.B, t.C) // вычисляются площади трёх треугольников
	area2 := areaOfTriangle(t.A, point, t.C) //образованных тестовой точкой и
	area3 := areaOfTriangle(t.A, t.B, point) //каждой парой вершин исходного треугольника

	totalArea := area1 + area2 + area3 //суммируем
	// если сумма этих трёх площадей равна площади исходного треугольника то точка находится внутри
	return totalArea == t.GetArea()
}

// вычисляет расстояние между двумя точками
func (t *TriangleExample) distance(p1, p2 Point) float64 {
	dx := p1.X - p2.X
	dy := p1.Y - p2.Y
	return math.Sqrt(dx*dx + dy*dy)
}

// возвр периметр треугольника
func (t *TriangleExample) GetPerimeter() float64 {
	return t.distance(t.A, t.B) + t.distance(t.B, t.C) + t.distance(t.C, t.A)
}
