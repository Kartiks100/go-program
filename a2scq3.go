package main

import "fmt"


func sumAndProduct(a int, b int) (int, int) {
	sum := a + b
	product := a * b
}

func main() {
	var num1, num2 int

	fmt.Print("Enter first number: ")
	fmt.Scan(&num1)

	fmt.Print("Enter second number: ")
	fmt.Scan(&num2)

	s, p := sumAndProduct(num1, num2) 
	fmt.Println("Sum =", s)
	fmt.Println("Product =", p)
}
