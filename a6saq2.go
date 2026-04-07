package main

import (
	"calculator"
	"fmt"
)

func main() {
	var choice int
	var num1, num2 float64

	fmt.Println("Simple Calculator")
	fmt.Println("1. Add")
	fmt.Println("2. Subtract")
	fmt.Println("3. Multiply")
	fmt.Println("4. Divide")

	fmt.Print("Enter your choice: ")
	fmt.Scan(&choice)

	fmt.Print("Enter two numbers: ")
	fmt.Scan(&num1, &num2)

	switch choice {
	case 1:
		fmt.Println("Result:", calculator.Add(num1, num2))
	case 2:
		fmt.Println("Result:", calculator.Subtract(num1, num2))
	case 3:
		fmt.Println("Result:", calculator.Multiply(num1, num2))
	case 4:
		if num2 == 0 {
			fmt.Println("Error: Division by zero")
		} else {
			fmt.Println("Result:", calculator.Divide(num1, num2))
		}
	default:
		fmt.Println("Invalid choice")
	}
}
