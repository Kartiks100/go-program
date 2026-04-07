package main

import "fmt"

type student struct {
	name  string
	roll  int
	marks int
}

func (s *student) show() {
	fmt.Println("Student Name:", s.name)
	fmt.Println("Roll No:", s.roll)
	fmt.Println("Marks:", s.marks)
}

func main() {

	s1 := student{
		name:  "Rahul",
		roll:  101,
		marks: 85,
	}

	s1.show()
}
