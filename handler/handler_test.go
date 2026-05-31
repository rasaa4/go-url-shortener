package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCreateShortURLHandler(t *testing.T) {
	body := `{"long_url":"http://google.com"}`
	req := httptest.NewRequest(
		http.MethodPost,
		"/shorten",
		strings.NewReader(body),
	)
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	CreateShortURLHandler(rr, req)
	if rr.Code != http.StatusCreated {
		t.Fatalf(
			"expected status %d,got %d",
			http.StatusCreated,
			rr.Code,
		)
	}

}
