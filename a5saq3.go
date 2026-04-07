package main

import (
	"fmt"
)

func handleEven(evenCh chan int, done chan bool) {
	fmt.Println("Even numbers received:")
	for num := range evenCh {
		fmt.Println(num)
	}
	done <- true
}

func handleOdd(oddCh chan int, done chan bool) {
	fmt.Println("Odd numbers received:")
	for num := range oddCh {
		fmt.Println(num)
	}
	done <- true
}

func main() {

	numbers := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}

	evenCh := make(chan int)
	oddCh := make(chan int)
	done := make(chan bool)

	go handleEven(evenCh, done)
	go handleOdd(oddCh, done)

	for _, num := range numbers {
		if num%2 == 0 {
			evenCh <- num
		} else {
			oddCh <- num
		}
	}

	close(evenCh)
	close(oddCh)

	<-done
	<-done

	fmt.Println("All numbers processed.")
}
