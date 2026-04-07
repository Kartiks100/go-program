package main

import "fmt"

type Array struct {
	arr1 [5]int
	arr2 [5]int
}

func (a *Array) copyArray() {
	for i := 0; i < len(a.arr1); i++ {
		a.arr2[i] = a.arr1[i]
	}
}

func (a Array) show() {
	fmt.Println("First Array:", a.arr1)
	fmt.Println("Second Array:", a.arr2)
}

func main() {
	a := Array{
		arr1: [5]int{1, 2, 3, 4, 5},
	}

	a.copyArray()
	a.show()
}
