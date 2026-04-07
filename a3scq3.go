package main

import "fmt"

func main() {

	
	slice1 := []int{10, 20, 30}
	fmt.Println("Original Slice:", slice1)
	fmt.Println("Length:", len(slice1), "Capacity:", cap(slice1))

	
	slice1 = append(slice1, 40, 50)
	fmt.Println("\nAfter Append:", slice1)
	fmt.Println("Length:", len(slice1), "Capacity:", cap(slice1))

	
	index := 2
	slice1 = append(slice1[:index], slice1[index+1:]...)
	fmt.Println("\nAfter Removing element at index 2:", slice1)

	
	slice2 := make([]int, len(slice1))
	copy(slice2, slice1)
	fmt.Println("\nCopied Slice:", slice2)

	
	slice1[0] = 100
	fmt.Println("\nAfter modifying original slice:")
	fmt.Println("Original Slice:", slice1)
	fmt.Println("Copied Slice:", slice2)

	// 5. Slicing operation
	subSlice := slice1[1:3]
	fmt.Println("\nSub Slice (index 1 to 2):", subSlice)
}
