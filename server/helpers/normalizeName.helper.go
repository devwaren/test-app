package helpers

import "strings"

func NormalizeName(name string) string {
	name = strings.ToLower(name)             // Convert to lowercase
	name = strings.ReplaceAll(name, " ", "") // Remove all spaces
	return name
}
