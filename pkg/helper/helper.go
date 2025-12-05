package helper

import (
	"math/rand"
	"strings"
)

func SearchLike(search string) string {
	var builder strings.Builder
	for _, char := range search {
		if char == '%' {
			builder.WriteString(`\%`)
		} else {
			builder.WriteRune(char)
		}
	}
	return "%" + builder.String() + "%"
}

func GeneratePassword(length int) string {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	password := make([]byte, length)
	for i := range password {
		password[i] = charset[rand.Intn(len(charset))]
	}
	return string(password)
}
