package main

import "fmt"

func main() {
	n := 10
	ch := make(chan int, n)

	a, b := 0, 1
	for i := 0; i < n; i++ {
		ch <- a
		a, b = b, a+b
	}

	close(ch)

	fmt.Println("Fibonacci series:")
	for num := range ch {
		fmt.Print(num, " ")
	}
	fmt.Println()
}
