package main

import "fmt"

func IsPalindrome(x int) bool {
	if x < 0 {
		return false
	}
	original := x
	reversed := 0
	for x > 0 {
		digit := x % 10
		reversed = reversed*10 + digit
		x /= 10
	}
	if reversed == original {
		return true
	}
	return false
}

func main() {
	fmt.Println(IsPalindrome(121))
	fmt.Println(IsPalindrome(10))
}
