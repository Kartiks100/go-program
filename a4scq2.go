package main

import "fmt"

type Student struct {
	rollno     int
	name       string
	percentage float64
}

func showDescending(s []Student) {
	var temp Student
	n := len(s)

	for i := 0; i < n; i++ {
		for j := i + 1; j < n; j++ {
			if s[i].percentage < s[j].percentage {
				temp = s[i]
				s[i] = s[j]
				s[j] = temp
			}
		}
	}

	fmt.Println("\nStudents in Descending Order of Percentage:")
	for i := 0; i < n; i++ {
		fmt.Println("Roll No:", s[i].rollno, "Name:", s[i].name, "Percentage:", s[i].percentage)
	}
}

func main() {
	var n int

	fmt.Print("Enter number of students: ")
	fmt.Scan(&n)

	students := make([]Student, n)

	for i := 0; i < n; i++ {
		fmt.Println("\nEnter details of student", i+1)
		fmt.Print("Roll No: ")
		fmt.Scan(&students[i].rollno)
		fmt.Print("Name: ")
		fmt.Scan(&students[i].name)
		fmt.Print("Percentage: ")
		fmt.Scan(&students[i].percentage)
	}

	showDescending(students)
}
