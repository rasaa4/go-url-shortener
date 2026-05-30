package utils

import (
	"math/rand"
)

func GenerateCode(length int) string {
	const chars = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	randomCode := make([]byte, length)
	for i := range randomCode {
		index := rand.Intn(len(chars))
		randomCode[i] = chars[index]
	}
	return string(randomCode)
}
