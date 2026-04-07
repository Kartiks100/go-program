package main

import "fmt"


func isPalindrome(num int) bool {
	original := num
	reverse := 0

	
	if num < 0 {
		return false
	}

	for num != 0 {
		digit := num % 10
		reverse = reverse*10 + digit
		num = num / 10
	}

	return original == reverse
}

func main() {
	var number int

	fmt.Print("Enter a number: ")
	fmt.Scan(&number)

	if isPalindrome(number) {
		fmt.Println(number, "is a palindrome number.")
	} else {
		fmt.Println(number, "is NOT a palindrome number.")
	}
}
