package main

import "fmt"

func main() {
	var choice int
	var a, b float64

	fmt.Println("Arithmetic Operations")
	fmt.Println("1. Addition")
	fmt.Println("2. Subtraction")
	fmt.Println("3. Multiplication")
	fmt.Println("4. Division")

	fmt.Print("Enter your choice (1-4): ")
	fmt.Scan(&choice)

	fmt.Print("Enter first number: ")
	fmt.Scan(&a)

	fmt.Print("Enter second number: ")
	fmt.Scan(&b)

	switch choice {
	case 1:
		fmt.Println("Result =", a+b)
	case 2:
		fmt.Println("Result =", a-b)
	case 3:
		fmt.Println("Result =", a*b)
	case 4:
		if b != 0 {
			fmt.Println("Result =", a/b)
		} else {
			fmt.Println("Division by zero is not allowed")
		}
	default:
		fmt.Println("Invalid choice")
	}
}
