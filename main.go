package main

import (
	"fmt"
	"net/http"
	"gogul/internal"
)

func main() {
	http.HandleFunc("/", internal.HomeHandler)
	http.HandleFunc("/redirect", internal.RedirectHandler)
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	fmt.Println("Server running at http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}
