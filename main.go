package main

import (
	"fmt"
	"net/http"
)

func home_page(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Hello site!")
}

func services_page(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Hello services!")
}

func handleRequest() {
	http.HandleFunc("/", home_page)
	http.HandleFunc("/services", services_page)
	http.ListenAndServe(":4200", nil)
}

func main() {
	handleRequest()

}
