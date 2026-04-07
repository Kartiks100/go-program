package main

import "fmt"

type author struct {
	name string
	age  int
	book string
}

func (a author) show() {
	fmt.Println("Author Name:", a.name)
	fmt.Println("Age:", a.age)
	fmt.Println("Book:", a.book)
}

func main() {

	a1 := author{
		name: "R.K. Narayan",
		age:  50,
		book: "Malgudi Days",
	}

	a1.show()
}
