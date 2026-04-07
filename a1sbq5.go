package main

import "fmt"

func main() {
	
	ptr := new(int)

	fmt.Println("Value of ptr:", ptr)         
	fmt.Println("Value stored at ptr:", *ptr) 
	
	*ptr = 25
	fmt.Println("Updated value:", *ptr)

	
	type Student struct {
		name string
		age  int
	}

	stud := new(Student)

	fmt.Println("Student details:", *stud) 
	stud.name = "John"
	stud.age = 20

	fmt.Println("Updated Student:", *stud)
}
