package main

import (
	"fmt"
	"log"
	"net/http"
)

func handleHello(w http.ResponseWriter, r *http.Request) {
	// TODO 1: write a greeting to w
	fmt.Fprintln(w, "hi")
}

func main() {
	mux := http.NewServeMux()
	// TODO 2: register handleHello for GET /hello
	mux.HandleFunc("GET /hello", handleHello)

	log.Println("listening on http://localhost:8080")
	// TODO 3: start the server and store the returned error in err
	err := http.ListenAndServe("localhost:8080", mux)

	if err != nil {
		log.Fatal(err) // print and exit with code 1
	}
}
