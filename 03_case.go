package main

import (
	"strconv"
	"strings"
)

func ApplyCase(text string) string {
	words := strings.Fields(text)

	for i := 0; i < len(words); i++ {
		if strings.HasPrefix(words[i], "(up") ||
			strings.HasPrefix(words[i], "(low") ||
			strings.HasPrefix(words[i], "(cap") {

			count := 1

			if strings.Contains(words[i], ",") {
				parts := strings.Split(words[i], ",")
				num := strings.TrimSuffix(strings.TrimSpace(parts[1]), ")")
				if n, err := strconv.Atoi(num); err == nil {
					count = n
				}
			}

			start := i - count
			if start < 0 {
				start = 0
			}

			for j := start; j < i; j++ {
				switch {
				case strings.HasPrefix(words[i], "(up"):
					words[j] = strings.ToUpper(words[j])
				case strings.HasPrefix(words[i], "(low"):
					words[j] = strings.ToLower(words[j])
				case strings.HasPrefix(words[i], "(cap"):
					words[j] = strings.ToUpper(words[j][:1]) + strings.ToLower(words[j][1:])
				}
			}

			words = append(words[:i], words[i+1:]...)
			i--
		}
	}

	return strings.Join(words, " ")
}





// package main

// import (
// 	"strconv"
// 	"strings"
// 	"unicode"
// )

// func ApplyCaseTransformations(text string) string {
// 	words := strings.Fields(text)

// 	for i := 0; i < len(words); i++ {
// 		if strings.HasPrefix(words[i], "(up") ||
// 			strings.HasPrefix(words[i], "(low") ||
// 			strings.HasPrefix(words[i], "(cap") {

// 			// Default number of words to change is 1
// 			count := 1

// 			// If a number is specified, like (up, 3)
// 			if strings.Contains(words[i], ",") {
// 				parts := strings.Split(words[i], ",")
// 				numStr := strings.TrimSuffix(strings.TrimSpace(parts[1]), ")")
// 				if n, err := strconv.Atoi(numStr); err == nil {
// 					count = n
// 				}
// 			}

// 			// Determine starting index for transformation
// 			start := i - count
// 			if start < 0 {
// 				start = 0
// 			}

// 			// Apply transformation to previous `count` words
// 			for j := start; j < i; j++ {
// 				switch {
// 				case strings.HasPrefix(words[i], "(up"):
// 					words[j] = strings.ToUpper(words[j])
// 				case strings.HasPrefix(words[i], "(low"):
// 					words[j] = strings.ToLower(words[j])
// 				case strings.HasPrefix(words[i], "(cap"):
// 					words[j] = capitalize(words[j])
// 				}
// 			}

// 			// Remove the instruction from the array
// 			words = append(words[:i], words[i+1:]...)
// 			i--
// 		}
// 	}

// 	return strings.Join(words, " ")
// }

// // Capitalize first letter, lowercase rest
// func capitalize(word string) string {
// 	if len(word) == 0 {
// 		return word
// 	}
// 	runes := []rune(word)
// 	runes[0] = unicode.ToUpper(runes[0])
// 	for i := 1; i < len(runes); i++ {
// 		runes[i] = unicode.ToLower(runes[i])
// 	}
// 	return string(runes)
// }