package main

import (
	"encoding/xml"
	"fmt"
	"os"
)

// Define structure matching XML
type Person struct {
	Name string `xml:"name"`
	Age  int    `xml:"age"`
	City string `xml:"city"`
}

func main() {
	// Open XML file
	file, err := os.Open("data.xml")
	if err != nil {
		fmt.Println("Error opening file:", err)
		return
	}
	defer file.Close()

	// Create struct instance
	var person Person

	// Decode XML into struct
	decoder := xml.NewDecoder(file)
	err = decoder.Decode(&person)
	if err != nil {
		fmt.Println("Error decoding XML:", err)
		return
	}

	// Display struct
	fmt.Println("Name:", person.Name)
	fmt.Println("Age:", person.Age)
	fmt.Println("City:", person.City)
}
