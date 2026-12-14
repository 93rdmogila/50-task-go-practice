package greet

import (
	"strings"
)

func Hello(name string) string {
	var normalizedName string = normalize(name)
	return "Hello, " + normalizedName + "!"
}
func normalize(name string) string {
	return strings.TrimSpace(name)
}
