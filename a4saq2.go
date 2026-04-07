package main

import "fmt"

type Numbers struct {
	a int
	b int
}

func (n Numbers) Multiply() int {
	return n.a * n.b
}

func main() {
	var num Numbers

	fmt.Print("Enter first number: ")
	fmt.Scan(&num.a)

	fmt.Print("Enter second number: ")
	fmt.Scan(&num.b)

	result := num.Multiply()

	fmt.Println("Multiplication:", result)
}
