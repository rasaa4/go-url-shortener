package handler

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"url-shortener/entity"
	"url-shortener/storage"
	"url-shortener/utils"
)

type Handler struct {
	store storage.Store
}

func NewHandler(store storage.Store) *Handler {
	return &Handler{
		store: store,
	}
}

func (h *Handler) CreateShortURLHandler(w http.ResponseWriter, r *http.Request) {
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

	//validate
	if req.LongURL == "" {
		http.Error(w, "url is required", http.StatusBadRequest)
		return
	}
	parsedURL, err := url.ParseRequestURI(req.LongURL)
	if err != nil {
		http.Error(w, "invalid url", http.StatusBadRequest)
		return
	}
	if parsedURL.Scheme == "" || parsedURL.Host == "" {
		http.Error(w, "invalid url", http.StatusBadRequest)
		return
	}

	code := utils.GenerateCode(6)
	h.store.Save(code, req.LongURL)
	response := entity.ShortURLResponse{
		ShortURL: "http://localhost:8080/" + code,
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(response)
}
func (h *Handler) RedirectHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method is not allowed", http.StatusBadRequest)
		return
	}
	code := strings.TrimPrefix(r.URL.Path, "/")

	longURL, ok := h.store.Get(code)
	if !ok {
		http.Error(w, "url not found", http.StatusNotFound)
		return
	}
	http.Redirect(w, r, longURL, http.StatusFound)
}
