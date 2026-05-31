package storage

import (
	"testing"
)

func TestMemoryStore_SaveAndGet(t *testing.T) {

	store := NewMemoryStore()
	store.Save("abc123", "http://test.com")

	value, ok := store.Get("abc123")
	if !ok {
		t.Fatal("expected key to exist")
	}

	if value != "http://test.com" {
		t.Fatalf("expected http://test.com, got %s", value)
	}
}
