package main

import "fmt"

type Shape interface {
	Area() float64
}

type Color interface {
	ShowColor()
}

type ColoredShape interface {
	Shape
	Color
}

type Rectangle struct {
	length float64
	width  float64
	color  string
}

func (r Rectangle) Area() float64 {
	return r.length * r.width
}

func (r Rectangle) ShowColor() {
	fmt.Println("Color:", r.color)
}

func main() {
	r := Rectangle{length: 10, width: 5, color: "Red"}

	var cs ColoredShape
	cs = r

	fmt.Println("Area:", cs.Area())
	cs.ShowColor()
}
