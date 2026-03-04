 
package main

import (
	"strings"
)

func isPunctuation(r rune) bool {
	switch r {
	case '.', ',', '!', '?', ':', ';':
		return true
	}
	return false
}

func FixPunctuation(text string) string {
	var result strings.Builder
	runes := []rune(text)

	for i := 0; i < len(runes); i++ {
		r := runes[i]

		if isPunctuation(r) {
			if result.Len() > 0 && result.String()[result.Len()-1] == ' ' {
				str := result.String()
				result.Reset()
				result.WriteString(str[:len(str)-1])
			}

			result.WriteRune(r)

			if i+1 < len(runes) && !isPunctuation(runes[i+1]) && runes[i+1] != ' ' {
				result.WriteRune(' ')
			}
		} else {
			result.WriteRune(r)
		}
	}

	return strings.Join(strings.Fields(result.String()), " ")
}

func FixQuotes(text string) string {
	text = strings.ReplaceAll(text, "' ", "'")
	text = strings.ReplaceAll(text, " '", "'")
	return text
}