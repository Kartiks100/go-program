package main

import (
	"fmt"
	"rectangle"
)

func main() {
	var length, width float64

	fmt.Print("Enter length: ")
	fmt.Scan(&length)

	fmt.Print("Enter width: ")
	fmt.Scan(&width)

	area := rectangle.Area(length, width)

	fmt.Println("Area of Rectangle:", area)
}
