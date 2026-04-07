package main

import (
	"fmt"
	"os"
)

func main() {
	var filename string

	fmt.Print("Enter file name: ")
	fmt.Scan(&filename)

	// Get file information
	fileInfo, err := os.Stat(filename)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	// Print file details
	fmt.Println("File Name:", fileInfo.Name())
	fmt.Println("Size (bytes):", fileInfo.Size())
	fmt.Println("Permissions:", fileInfo.Mode())
	fmt.Println("Last Modified:", fileInfo.ModTime())
	fmt.Println("Is Directory:", fileInfo.IsDir())
}
