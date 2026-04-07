package main

import "fmt"


type Student struct {
	RollNo  int
	Name    string
	Mark1   float64
	Mark2   float64
	Mark3   float64
	Total   float64
	Average float64
}

func main() {
	var n int
	fmt.Print("Enter number of students: ")
	fmt.Scan(&n)

	students := make([]Student, n)

	
	for i := 0; i < n; i++ {
		fmt.Printf("\nEnter details for student %d:\n", i+1)

		fmt.Print("Roll No: ")
		fmt.Scan(&students[i].RollNo)

		fmt.Print("Name: ")
		fmt.Scan(&students[i].Name)

		fmt.Print("Mark1: ")
		fmt.Scan(&students[i].Mark1)

		fmt.Print("Mark2: ")
		fmt.Scan(&students[i].Mark2)

		fmt.Print("Mark3: ")
		fmt.Scan(&students[i].Mark3)

		
		students[i].Total = students[i].Mark1 + students[i].Mark2 + students[i].Mark3
		students[i].Average = students[i].Total / 3
	}

	
	fmt.Println("\nStudent Details with Total and Average:")
	for i := 0; i < n; i++ {
		fmt.Printf("\nStudent %d:\n", i+1)
		fmt.Println("Roll No:", students[i].RollNo)
		fmt.Println("Name:", students[i].Name)
		fmt.Println("Mark1:", students[i].Mark1)
		fmt.Println("Mark2:", students[i].Mark2)
		fmt.Println("Mark3:", students[i].Mark3)
		fmt.Println("Total:", students[i].Total)
		fmt.Println("Average:", students[i].Average)
	}
}
