package main

import (
	"fmt"
	"os"
)

func main() {
	var filename string
	var content string

	fmt.Print("Enter file name: ")
	fmt.Scan(&filename)

	fmt.Print("Enter content to append: ")
	fmt.Scanln(&content)

	// Open file in append mode
	file, err := os.OpenFile(filename, os.O_APPEND|os.O_WRONLY|os.O_CREATE, 0644)
	if err != nil {
		fmt.Println("Error opening file:", err)
		return
	}
	defer file.Close()

	// Write content at the end
	_, err = file.WriteString(content + "\n")
	if err != nil {
		fmt.Println("Error writing to file:", err)
		return
	}

	fmt.Println("Content appended successfully!")
}
