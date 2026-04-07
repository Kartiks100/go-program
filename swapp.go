package main

import "fmt"

type number struct {
	a, b int
}

func (r *number) swap_PR() {
	r.b = r.a + r.b
	r.a = r.b - r.a
	r.b = r.b - r.a
}
func (r number) swap_VR() {
	r.b = r.a + r.b
	r.a = r.b - r.a
	r.b = r.b - r.a
}
func main() {
	N1 := Number{a: 10, b: 20}
	fmt.Printf("before swapping,numbers are %d and %d\n", N1.a, N1.b)
	(N1).swap_VR()
	fmt.Printf("after swapping by value receiver,numbers are %d and %d\n", N1.a, N1.b)
	fmt.Printf("\n before swapping,numbers are %d and %d\n", N1.a, N1.b)
	(&N1).swap_PR()
	fmt.Printf("after swapping by pointer receiver,numbers are %d and %d\n", N1.a, N1.b)
}
