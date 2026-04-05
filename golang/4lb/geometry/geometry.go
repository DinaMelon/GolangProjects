package geometry

import (
	"errors"
	"math"
)

// интерфейс для всех геометрических фигур
type Shape interface {
	Area() (float64, error)      //возвращает площадь и ошибку
	Perimeter() (float64, error) // периметр и ошибку
}

// Круг
type Circle struct {
	Radius float64
}

func (c Circle) Area() (float64, error) {
	if c.Radius <= 0 {
		return 0, errors.New("радиус круга должен быть положительным")
	}
	return math.Pi * c.Radius * c.Radius, nil // если все ок то формула площади πR^2 ошибки нет
}

func (c Circle) Perimeter() (float64, error) {
	if c.Radius <= 0 {
		return 0, errors.New("радиус круга должен быть положительным")
	}
	return 2 * math.Pi * c.Radius, nil //2πR периметр круга
}

// Прямоугольник
type Rectangle struct {
	Width, Height float64
}

func (r Rectangle) Area() (float64, error) {
	if r.Width <= 0 || r.Height <= 0 {
		return 0, errors.New("ширина и высота прямоугольника должны быть положительными")
	}
	return r.Width * r.Height, nil //высоту на ширину площадь
}

func (r Rectangle) Perimeter() (float64, error) {
	if r.Width <= 0 || r.Height <= 0 {
		return 0, errors.New("ширина и высота прямоугольника должны быть положительными")
	}
	return 2 * (r.Width + r.Height), nil
}

// Треугольник
type Triangle struct {
	A, B, C float64
}

func (t Triangle) Perimeter() (float64, error) {
	if !t.isValid() {
		return 0, errors.New("стороны треугольника некорректны")
	}
	return t.A + t.B + t.C, nil
}

func (t Triangle) Area() (float64, error) {
	if !t.isValid() {
		return 0, errors.New("стороны треугольника некорректны")
	}
	// Формула Герона
	p := (t.A + t.B + t.C) / 2
	return math.Sqrt(p * (p - t.A) * (p - t.B) * (p - t.C)), nil
}

// вспомогательная проверка
func (t Triangle) isValid() bool { // все стороны должны быть положительными
	return t.A > 0 && t.B > 0 && t.C > 0 &&
		t.A+t.B > t.C && // сумма двух сторон должна быть больше третьей
		t.A+t.C > t.B &&
		t.B+t.C > t.A
}
