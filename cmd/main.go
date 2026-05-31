package main

import (
	"fmt"
	"net/http"
	"url-shortener/handler"
	"url-shortener/storage"
)

func main() {
	store := storage.NewMemoryStore()
	h := handler.NewHandler(store)

	mux := http.NewServeMux()

	mux.HandleFunc("/shorten", h.CreateShortURLHandler)
	mux.HandleFunc("/", h.RedirectHandler)

	fmt.Println("server is running on port 8080")
	http.ListenAndServe(":8080", mux)

}
