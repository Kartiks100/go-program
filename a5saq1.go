package main

import "fmt"

func squareSum(num int, ch chan int) {
	sum := 0
	for num != 0 {
		digit := num % 10
		sum += digit * digit
		num = num / 10
	}
	ch <- sum
}

func cubeSum(num int, ch chan int) {
	sum := 0
	for num != 0 {
		digit := num % 10
		sum += digit * digit * digit
		num = num / 10
	}
	ch <- sum
}

func main() {
	var num int
	fmt.Print("Enter a number: ")
	fmt.Scan(&num)

	sqCh := make(chan int)
	cuCh := make(chan int)

	go squareSum(num, sqCh)
	go cubeSum(num, cuCh)

	sq := <-sqCh
	cu := <-cuCh

	fmt.Println("Sum of squares =", sq)
	fmt.Println("Sum of cubes =", cu)
	fmt.Println("Final sum of squares and cubes =", sq+cu)
}
