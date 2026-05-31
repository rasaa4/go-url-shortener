package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"url-shortener/storage"
)

func TestCreateShortURLHandler(t *testing.T) {
	store := storage.NewMemoryStore()
	h := NewHandler(store)
	body := `{"long_url":"http://google.com"}`
	req := httptest.NewRequest(
		http.MethodPost,
		"/shorten",
		strings.NewReader(body),
	)
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	h.CreateShortURLHandler(rr, req)
	if rr.Code != http.StatusCreated {
		t.Fatalf(
			"expected status %d,got %d",
			http.StatusCreated,
			rr.Code,
		)
	}

}
