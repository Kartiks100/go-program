package main

import (
	"fmt"
	"sort"
)

// Define Student struct
type Student struct {
	Name  string
	Marks int
}

func main() {
	// Create slice of students
	students := []Student{
		{"Amit", 85},
		{"Neha", 92},
		{"Raj", 78},
		{"Priya", 88},
	}

	
	sort.Slice(students, func(i, j int) bool {
		return students[i].Marks < students[j].Marks
	})

	
	fmt.Println("Students sorted by marks (ascending):")
	for _, s := range students {
		fmt.Printf("%s: %d\n", s.Name, s.Marks)
	}
}
