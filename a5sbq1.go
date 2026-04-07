package main

import "fmt"

func main() {

	ch := make(chan int, 5)

	ch <- 10
	ch <- 20
	ch <- 30

	fmt.Println("Channel capacity:", cap(ch))
	fmt.Println("Channel length (number of elements):", len(ch))

	fmt.Println("Reading values from channel:")
	fmt.Println(<-ch)
	fmt.Println(<-ch)

	fmt.Println("Modified channel length:", len(ch))

	ch <- 40
	ch <- 50

	fmt.Println("Final channel length:", len(ch))
}
