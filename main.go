package main

import (
	"fmt"
	"os"
	"strconv"
)

func add(a, b int) int {
	return a + b
}

func main() {
	if len(os.Args) < 3 {
		fmt.Println("Usage: Calculator: <num1> <num2>")
		return
	}

	num1, err1 := strconv.Atoi(os.Args[1])
	num2, err2 := strconv.Atoi(os.Args[2])

	if err1 != nil || err2 != nil {
		fmt.Println("Please enter a valid argument: ")
		return
	}

	fmt.Printf("The sum of %d and %d is %d\n ", num1, num2, add(num1, num2))

	fmt.Println("Hello ")
}
