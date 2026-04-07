package main

import "fmt"


func sumOfDigits(num int) int {
	if num == 0 {
		return 0
	}
	return (num % 10) + sumOfDigits(num/10)
}

func main() {
	var number int

	fmt.Print("Enter a number: ")
	fmt.Scan(&number)

	if number < 0 {
		number = -number
	}

	result := sumOfDigits(number)

	fmt.Println("Sum of digits =", result)
}
