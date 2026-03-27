package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

type User struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

var users = []User{
	{ID: 1, Name: "Alice"},
	{ID: 2, Name: "James"},
}

func getUser(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "Application/json")
	json.NewEncoder(w).Encode(users)
}

func main() {
	fmt.Println("I am a microservice")
	http.HandleFunc("/users", getUser)
	fmt.Println("Microservice running at port 8080")

	log.Fatal(http.ListenAndServe(":8080", nil))
}
