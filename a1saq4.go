package main

import "fmt"

func main() {
	var num int = 42

	fmt.Println("Value of num:", num)
	fmt.Println("Address of num:", &num)


	fmt.Printf("Address of num in hexadecimal: %p\n", &num)
}
