package main

import (
	"strconv"
	"strings"
)

func ApplyConversions(text string) string {
	words := strings.Fields(text)

	for i := 1; i < len(words); i++ {
		switch words[i] {
		case "(hex)":
			value, err := strconv.ParseInt(words[i-1], 16, 64)
			if err == nil {
				words[i-1] = strconv.FormatInt(value, 10)
			}
			words = append(words[:i], words[i+1:]...)
			i--
		case "(bin)":
			value, err := strconv.ParseInt(words[i-1], 2, 64)
			if err == nil {
				words[i-1] = strconv.FormatInt(value, 10)
			}
			words = append(words[:i], words[i+1:]...)
			i--
		}
	}

	return strings.Join(words, " ")
}