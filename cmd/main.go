package main

import (
	"fmt"
	"net/http"
	"url-shortener/handler"
)

func main() {

	mux := http.NewServeMux()

	mux.HandleFunc("/shorten", handler.CreateShortURLHandler)
	mux.HandleFunc("/", handler.RedirectHandler)

	fmt.Println("server is running on port 8080")
	http.ListenAndServe(":8080", mux)

}
