package handler

import (
	"encoding/json"
	"net/http"
	"strings"
	"url-shortener/entity"
	"url-shortener/storage"
	"url-shortener/utils"
)

func CreateShortURLHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method is not allowed", http.StatusBadRequest)
		return
	}
	var req entity.URLRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "invalid body", http.StatusBadRequest)
		return
	}
	code := utils.GenerateCode(6)
	storage.Memory[code] = req.LongURL
	response := entity.URL{
		ShortCode: code,
		LongURL:   req.LongURL,
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(response)
}
func RedirectHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method is not allowed", http.StatusBadRequest)
		return
	}
	code := strings.TrimPrefix(r.URL.Path, "/")
	longURL, ok := storage.Memory[code]
	if !ok {
		http.Error(w, "url not found", http.StatusNotFound)
		return
	}
	http.Redirect(w, r, longURL, http.StatusFound)
}
