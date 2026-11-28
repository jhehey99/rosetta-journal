package main

import "slices"
import "fmt"

// Reverse returns the characters of s in the opposite order.
func Reverse(s string) string {
	fmt.Println(s)

	var letters = []rune(s)
	fmt.Println(letters)

	slices.Reverse(letters)
	fmt.Println(letters)
	fmt.Println(string(letters))
	
	return string(letters)
}
