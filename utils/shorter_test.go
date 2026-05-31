package utils

import (
	"testing"
)

func TestGenerateCode(t *testing.T) {
	code := GenerateCode(6)
	if len(code) != 6 {
		t.Fatalf("expected length 6, got %d", len(code))
	}
	if code == "" {
		t.Fatal("generated code should not be empty")
	}
}
