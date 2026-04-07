package main

import "fmt"


func changeValue(num int) {
	num = num + 10
	fmt.Println("Inside function, num =", num)
}

func main() {
	number := 20
	fmt.Println("Before function call, number =", number)

	changeValue(number) 

	fmt.Println("After function call, number =", number)
}
