package main

import (
	"fmt"
	"myapp/mathops"
)

func main() {
	var a, b int

	fmt.Print("Enter two integers: ")
	fmt.Scan(&a, &b)

	result := mathops.Add(a, b)
	fmt.Println("Sum:", result)
}
