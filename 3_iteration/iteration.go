package iteration

import "strings"

func Repeat(char string, repeatCount int) string {
	var repeated strings.Builder
	for range repeatCount {
		repeated.WriteString(char)
	}

	return repeated.String()
}
