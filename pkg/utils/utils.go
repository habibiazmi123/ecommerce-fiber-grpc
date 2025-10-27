package utils

import "strings"

func SanitizeInput(input string) string {
	return strings.ToLower(strings.TrimSpace(input))
}
