package Shapes

import (
	"fmt"
	"math"
)

type Shape interface {
	Area() float64
	Perimeter() float64
}

type Rectangle struct {
	Width  float64
	Height float64
}

type Square struct {
	Side float64
}

type Triangle struct {
	Side1 float64
	Side2 float64
	Side3 float64
}

type Circle struct {
	Radius float64
}

func (t Triangle) Area() float64 {
	p := (t.Side1 + t.Side2 + t.Side3) / 2
	return math.Sqrt(p * (p - t.Side1) * (p - t.Side2) * (p - t.Side3))
}

func (t Triangle) Perimeter() float64 {
	return t.Side1 + t.Side2 + t.Side3
}

func (c Circle) Area() float64 {
	return math.Pi * c.Radius * c.Radius
}

func (c Circle) Perimeter() float64 {
	return math.Pi * c.Radius * 2
}

func (r Rectangle) Area() float64 {
	return r.Height * r.Width
}

func (r Rectangle) Perimeter() float64 {
	return r.Height*2 + r.Width*2
}

func (s Square) Area() float64 {
	return s.Side * s.Side
}

func (s Square) Perimeter() float64 {
	return s.Side * 4
}

func Demo() {
	shapes := []Shape{
		Rectangle{Width: 5, Height: 4},
		Square{Side: 6},
		Triangle{Side1: 2, Side2: 4, Side3: 3},
		Circle{Radius: 6},
	}

	fmt.Println("Shapes:")
	for _, shape := range shapes {
		fmt.Println("Perimeter: ", shape.Perimeter(), "\nArea: ", shape.Area(), "\n")
	}
}
