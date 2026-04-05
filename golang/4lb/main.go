package main

import (
	"4lb/geometry"
	"fmt"
)

func main() {
	fmt.Println("\n--------Фигуры-------- ")
	c := geometry.Circle{Radius: 5}
	r := geometry.Rectangle{Width: 4, Height: 3}
	t := geometry.Triangle{A: 3, B: 4, C: 5}
	bad := geometry.Triangle{A: 1, B: 2, C: 10} // некорректный треугольник

	// объявляем срез фигур тип элементов интерфейс Shape значит можно хранить любые фигуры реализующие методы Area() и Perimeter()
	var shapes []geometry.Shape
	shapes = append(shapes, c, r, t, bad)

	// перебор всех фигур
	for _, s := range shapes {
		// считаем площадь фигуры одновременно получаем возможную ошибку
		area, errA := s.Area()
		perim, errP := s.Perimeter()

		fmt.Printf("%T: ", s) //%T выводит тип переменной
		if errA != nil {
			fmt.Println("Ошибка площади:", errA)
		} else if errP != nil {
			fmt.Println("Ошибка периметра:", errP)
		} else {
			fmt.Printf("Площадь = %.2f, Периметр = %.2f\n", area, perim)
		}
	}
}
