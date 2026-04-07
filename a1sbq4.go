package main

import "fmt"

func main() {

	x := 10

	p := &x

	pp := &p

	fmt.Println("Value of x:", x)
	fmt.Println("Address of x:", &x)

	fmt.Println("\nPointer p (address of x):", p)
	fmt.Println("Value at p (*p):", *p)

	fmt.Println("\nPointer to pointer pp (address of p):", pp)
	fmt.Println("Value at pp (*pp):", *pp)
	fmt.Println("Value at **pp:", **pp)

	
	**pp = 50

	fmt.Println("\nAfter modifying using **pp:")
	fmt.Println("Value of x:", x)
}
