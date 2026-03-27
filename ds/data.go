package main

import "fmt"

type Book struct {
	Title  string
	Author string
	Pages  int
}

func main() {
	// Arrays: fixed allocation
	var numbers = [5]int{10, 20, 30, 40, 50}
	fmt.Println("Array:", numbers)

	// Slices: dynamic flexible view into the array
	var fruits = []string{"apple", "mango", "banana", "orange"}
	fruits = append(fruits, "avocado")
	fmt.Println("Fruits: ", fruits)

	// Map: key-value pairs for quickie lookup
	capital := map[string]string{
		"Kenya":    "Nairobi",
		"Uganda":   "Kampala",
		"Tanzania": "Dar es salaam",
		"Rwanda":   "Kigali",
	}

	capital["Egypt"] = "Cairo"
	fmt.Println("Map of capitals: ", capital)

	// Struct: custom composite data types.
	book := Book{Title: "Go in action", Author: "William Kennedy", Pages: 300}
	fmt.Printf("Book details: %+v \n", book)
}
