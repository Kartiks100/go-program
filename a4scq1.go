package main

import "fmt"

func main() {

	var value interface{}

	value = 100
	fmt.Println("Integer value:", value.(int))

	value = "Hello Go"
	fmt.Println("String value:", value.(string))

	fmt.Println("Float value:", value.(float64))
}
