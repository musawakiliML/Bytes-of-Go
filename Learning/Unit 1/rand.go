package main

import (
	"fmt"
	"math/rand"
)

func main() {
	fmt.Println("My Guessing Program!!! (1 - 10)")

	// Generate a number between 1 and 10
	var num = rand.Intn(10) + 1
	fmt.Println("The Number is:", num)

	num = rand.Intn(10) + 1
	fmt.Println("The Number is:", num)
}
