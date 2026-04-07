package main

import "fmt"

func main() {

	ch := make(chan int, 5)

	for i := 1; i <= 5; i++ {
		ch <- i
	}

	close(ch)

	fmt.Println("Values received from channel:")
	for val := range ch {
		fmt.Println(val)
	}
}
