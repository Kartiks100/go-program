package main

import "fmt"

func main() {
	var num int

	fmt.Print("Enter a number: ")
	fmt.Scan(&num)

	
	if num >= -9 && num <= 9 {
		fmt.Println("The number is a single digit number.")
	} else {
		fmt.Println("The number is NOT a single digit number.")
	}
}
