package main

import (
	"fmt"
	"net/http"
)

func homeServer(w http.ResponseWriter, req *http.Request) {
	fmt.Fprint(w, "I am James and welcome to my go web server")
}

func main() {
	http.HandleFunc("/", homeServer)
	fmt.Println("Starting server at port: 8080....")
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Println("Error starting the server: ", err)
	}
}
