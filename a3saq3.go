package main

import "fmt"

func main() {
	
	numbers := []int{
		10,
		20,
		30,
		40,
		50,
	}

	fmt.Println("Slice elements are:")

	
	for i, value := range numbers {
		fmt.Printf("Element %d: %d\n", i, value)
	}
}
