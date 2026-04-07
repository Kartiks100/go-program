package main

import (
	"fmt"
)


func concatenate(str1 *string, str2 *string) string {
	return *str1 + *str2
}

func main() {
	var s1, s2 string

	fmt.Print("Enter first string: ")
	fmt.Scanln(&s1)

	fmt.Print("Enter second string: ")
	fmt.Scanln(&s2)

	
	result := concatenate(&s1, &s2)

	fmt.Println("Concatenated string:", result)
}
